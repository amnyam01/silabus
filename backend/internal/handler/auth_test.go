package handler

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"backend/internal/model"
	"backend/internal/service"
)

const (
	testAPIOrigin   = "https://api.example.test"
	testFrontendURL = "https://app.example.test"
	testLogoutURL   = "https://keycloak.example.test/logout"
)

type testIdentityProvider struct {
	calls     int
	challenge string
	register  bool
}

func (provider *testIdentityProvider) AuthorizationURL(state, challenge string, register bool) string {
	provider.challenge = challenge
	provider.register = register
	return "https://keycloak.example.test/login?state=" + url.QueryEscape(state)
}

func (provider *testIdentityProvider) Exchange(_ context.Context, code, verifier string) (model.Identity, error) {
	provider.calls++
	hash := sha256.Sum256([]byte(verifier))
	if code != "test-code" || base64.RawURLEncoding.EncodeToString(hash[:]) != provider.challenge {
		return model.Identity{}, model.ErrInvalidIdentity
	}
	return model.Identity{ID: "test-user", Groups: []string{"/Students/Group A"}}, nil
}

type testSessions struct {
	users map[[32]byte]model.User
}

func (sessions testSessions) CreateSession(_ context.Context, user model.User, _ []string, hash [32]byte, _ time.Time) error {
	sessions.users[hash] = user
	return nil
}

func (sessions testSessions) FindSessionUser(_ context.Context, hash [32]byte) (model.User, error) {
	user, found := sessions.users[hash]
	if !found {
		return model.User{}, model.ErrSessionNotFound
	}
	return user, nil
}

func (sessions testSessions) DeleteSession(_ context.Context, hash [32]byte) error {
	delete(sessions.users, hash)
	return nil
}

func TestAuthLoginAndLogout(t *testing.T) {
	provider := &testIdentityProvider{}
	sessions := testSessions{users: make(map[[32]byte]model.User)}
	auth := service.NewAuth(provider, sessions, service.RoleGroups{Student: "/Students"})
	router := NewRouter(service.NewHealth(testDatabase{}))
	RegisterAuth(router, auth, auth, AuthSettings{
		APIOrigin: testAPIOrigin, FrontendURL: testFrontendURL, LogoutURL: testLogoutURL,
	})

	registration := authRequest(router, http.MethodGet, "/register", "", nil)
	if registration.Code != http.StatusFound || !provider.register {
		t.Fatal("registration did not start the registration flow")
	}
	login := authRequest(router, http.MethodGet, "/login", "", nil)
	loginCookie := responseCookie(t, login, "__Host-silabus_login")
	location, err := url.Parse(login.Header().Get("Location"))
	if err != nil || login.Code != http.StatusFound || location.Query().Get("state") == "" {
		t.Fatalf("invalid login redirect: %d", login.Code)
	}

	invalidCallback := authRequest(router, http.MethodGet, "/callback?code=test-code&state=wrong", "", loginCookie)
	if invalidCallback.Code != http.StatusBadRequest || provider.calls != 0 {
		t.Fatal("callback accepted a mismatched state")
	}

	callback := authRequest(router, http.MethodGet,
		"/callback?code=test-code&state="+url.QueryEscape(location.Query().Get("state")), "", loginCookie)
	if callback.Code != http.StatusSeeOther || callback.Header().Get("Location") != testFrontendURL+"/" {
		t.Fatalf("callback status = %d, body = %s", callback.Code, callback.Body.String())
	}
	sessionCookie := responseCookie(t, callback, "__Host-silabus_session")
	if !sessionCookie.Secure || !sessionCookie.HttpOnly || sessionCookie.SameSite != http.SameSiteLaxMode {
		t.Fatal("session cookie is missing security attributes")
	}

	me := authRequest(router, http.MethodGet, "/auth/me", testFrontendURL, sessionCookie)
	if me.Code != http.StatusOK || me.Header().Get("Access-Control-Allow-Origin") != testFrontendURL {
		t.Fatalf("profile status = %d", me.Code)
	}

	badLogout := authRequest(router, http.MethodPost, "/logout", "https://other.example.test", sessionCookie)
	if badLogout.Code != http.StatusForbidden || len(sessions.users) != 1 {
		t.Fatal("logout accepted a different origin")
	}

	logout := authRequest(router, http.MethodPost, "/logout", testFrontendURL, sessionCookie)
	if logout.Code != http.StatusSeeOther || logout.Header().Get("Location") != testLogoutURL {
		t.Fatalf("logout status = %d", logout.Code)
	}
	afterLogout := authRequest(router, http.MethodGet, "/auth/me", "", sessionCookie)
	if afterLogout.Code != http.StatusUnauthorized {
		t.Fatal("revoked session still grants access")
	}
}

func TestAuthRegistrationDisabled(t *testing.T) {
	provider := &testIdentityProvider{}
	auth := service.NewAuth(provider, testSessions{}, service.RoleGroups{})
	router := NewRouter(service.NewHealth(testDatabase{}))
	RegisterAuth(router, auth, auth, AuthSettings{
		APIOrigin: testAPIOrigin, FrontendURL: testFrontendURL, LogoutURL: testLogoutURL,
		DisableRegistration: true,
	})

	registration := authRequest(router, http.MethodGet, "/register", "", nil)
	login := authRequest(router, http.MethodGet, "/login", "", nil)
	if registration.Code != http.StatusNotFound || login.Code != http.StatusFound {
		t.Fatalf("registration status = %d, login status = %d", registration.Code, login.Code)
	}
}

func authRequest(router http.Handler, method, path, origin string, cookie *http.Cookie) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, path, nil)
	if origin != "" {
		request.Header.Set("Origin", origin)
	}
	if cookie != nil {
		request.AddCookie(cookie)
	}
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	return response
}

func responseCookie(t *testing.T, response *httptest.ResponseRecorder, name string) *http.Cookie {
	t.Helper()
	for _, cookie := range response.Result().Cookies() {
		if cookie.Name == name {
			return cookie
		}
	}
	t.Fatalf("response is missing cookie %s", name)
	return nil
}
