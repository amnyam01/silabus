package handler

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"net/http"
	"testing"

	"backend/internal/model"
	"backend/internal/service"
)

type testGroupLister struct {
	user model.User
}

func (groups *testGroupLister) List(_ context.Context, user model.User) ([]model.Group, error) {
	groups.user = user
	return []model.Group{}, nil
}

func TestGroupsRequiresSession(t *testing.T) {
	user := model.User{ID: "signed-in-user", Role: model.RoleTeacher}
	tokenBytes := sha256.Sum256([]byte("test-session"))
	token := base64.RawURLEncoding.EncodeToString(tokenBytes[:])
	sessions := testSessions{users: map[[32]byte]model.User{
		sha256.Sum256([]byte(token)): user,
	}}
	auth := service.NewAuth(nil, sessions, service.RoleGroups{})
	groups := &testGroupLister{}
	router := NewRouter(service.NewHealth(testDatabase{}))
	RegisterGroups(router, auth, groups, AuthSettings{APIOrigin: testAPIOrigin, FrontendURL: testFrontendURL})

	response := authRequest(router, http.MethodGet, "/groups", testFrontendURL, nil)
	if response.Code != http.StatusUnauthorized || groups.user.ID != "" {
		t.Fatalf("request without session got %d, user = %+v", response.Code, groups.user)
	}

	cookie := &http.Cookie{Name: "__Host-silabus_session", Value: token}
	response = authRequest(router, http.MethodGet, "/groups", testFrontendURL, cookie)
	if response.Code != http.StatusOK || response.Body.String() != "[]" || groups.user != user {
		t.Fatalf("authenticated request got %d, body = %s, user = %+v", response.Code, response.Body.String(), groups.user)
	}
}

type testGroupSyncer struct {
	calls int
}

func (catalog *testGroupSyncer) Sync(context.Context) (int, error) {
	catalog.calls++
	return 2, nil
}

func TestGroupSyncRequiresAdminAndTrustedOrigin(t *testing.T) {
	tests := []struct {
		name   string
		role   model.Role
		origin string
		status int
		calls  int
	}{
		{"teacher", model.RoleTeacher, testFrontendURL, http.StatusForbidden, 0},
		{"untrusted origin", model.RoleAdmin, "https://other.example.test", http.StatusForbidden, 0},
		{"admin", model.RoleAdmin, testFrontendURL, http.StatusOK, 1},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			tokenBytes := sha256.Sum256([]byte("test-admin-session"))
			token := base64.RawURLEncoding.EncodeToString(tokenBytes[:])
			sessions := testSessions{users: map[[32]byte]model.User{
				sha256.Sum256([]byte(token)): {ID: "signed-in-user", Role: test.role},
			}}
			auth := service.NewAuth(nil, sessions, service.RoleGroups{})
			catalog := &testGroupSyncer{}
			router := NewRouter(service.NewHealth(testDatabase{}))
			RegisterGroupSync(router, auth, catalog, AuthSettings{APIOrigin: testAPIOrigin, FrontendURL: testFrontendURL})

			cookie := &http.Cookie{Name: "__Host-silabus_session", Value: token}
			response := authRequest(router, http.MethodPost, "/groups/sync", test.origin, cookie)
			if response.Code != test.status || catalog.calls != test.calls {
				t.Fatalf("sync got %d and %d calls, want %d and %d", response.Code, catalog.calls, test.status, test.calls)
			}
		})
	}
}
