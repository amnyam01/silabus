package handler

import (
	"context"
	"crypto/subtle"
	"errors"
	"log"
	"net/http"
	"strings"

	"backend/internal/middleware"
	"backend/internal/model"
	"backend/internal/service"

	"github.com/gin-gonic/gin"
)

const CallbackPath = "/callback"

const (
	sessionCookie = "silabus_session"
	loginCookie   = "silabus_login"
)

type authFlow interface {
	StartLogin(register bool) (service.Login, error)
	CompleteLogin(ctx context.Context, code, verifier string) (string, error)
	Logout(ctx context.Context, token string) error
}

type authSessions interface {
	SessionUser(ctx context.Context, token string) (model.User, error)
}

type AuthSettings struct {
	APIOrigin           string
	FrontendURL         string
	LogoutURL           string
	DisableRegistration bool
}

type authHandler struct {
	flow        authFlow
	settings    AuthSettings
	secure      bool
	sessionName string
	loginName   string
}

func newAuthHandler(settings AuthSettings) authHandler {
	auth := authHandler{
		settings: settings, secure: strings.HasPrefix(settings.APIOrigin, "https://"),
		sessionName: sessionCookie, loginName: loginCookie,
	}
	if auth.secure {
		auth.sessionName = "__Host-" + auth.sessionName
		auth.loginName = "__Host-" + auth.loginName
	}

	return auth
}

func RegisterAuth(router *gin.Engine, flow authFlow, sessions authSessions, settings AuthSettings) {
	auth := newAuthHandler(settings)
	auth.flow = flow
	routes := router.Group("", auth.responseHeaders)
	routes.GET("/login", auth.startLogin(false))
	if !settings.DisableRegistration {
		routes.GET("/register", auth.startLogin(true))
	}
	routes.GET(CallbackPath, auth.callback)
	routes.POST("/logout", auth.logout)
	routes.GET("/auth/me", middleware.RequireSession(sessions, auth.sessionName, currentUser))
}

func (auth authHandler) startLogin(register bool) gin.HandlerFunc {
	return func(request *gin.Context) {
		login, err := auth.flow.StartLogin(register)
		if err != nil {
			log.Print("start login: generate login state failed")
			request.JSON(http.StatusInternalServerError, gin.H{"error": "login unavailable"})
			return
		}

		auth.setCookie(request, auth.loginName, login.State+"."+login.Verifier, int(service.LoginLifetime.Seconds()))
		request.Redirect(http.StatusFound, login.URL)
	}
}

func (auth authHandler) callback(request *gin.Context) {
	cookie, err := request.Cookie(auth.loginName)
	auth.setCookie(request, auth.loginName, "", -1)
	state, verifier, valid := strings.Cut(cookie, ".")
	code := request.Query("code")
	if err != nil || !valid || state == "" || verifier == "" || code == "" ||
		subtle.ConstantTimeCompare([]byte(state), []byte(request.Query("state"))) != 1 {
		request.JSON(http.StatusBadRequest, gin.H{"error": "invalid login callback"})
		return
	}

	token, err := auth.flow.CompleteLogin(request.Request.Context(), code, verifier)
	if err != nil {
		auth.loginError(request, err)
		return
	}

	auth.setCookie(request, auth.sessionName, token, int(service.SessionLifetime.Seconds()))
	request.Redirect(http.StatusSeeOther, auth.settings.FrontendURL+"/")
}

func (auth authHandler) loginError(request *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrNoAppRole), errors.Is(err, model.ErrUserDisabled):
		request.JSON(http.StatusForbidden, gin.H{"error": "access denied"})
	case errors.Is(err, model.ErrInvalidIdentity):
		log.Printf("complete login: %v", err)
		request.JSON(http.StatusUnauthorized, gin.H{"error": "identity verification failed"})
	default:
		log.Print("complete login: identity provider or database operation failed")
		request.JSON(http.StatusInternalServerError, gin.H{"error": "login unavailable"})
	}
}

func (auth authHandler) logout(request *gin.Context) {
	origin := request.GetHeader("Origin")
	if origin != auth.settings.APIOrigin && origin != auth.settings.FrontendURL {
		request.JSON(http.StatusForbidden, gin.H{"error": "origin not allowed"})
		return
	}
	token, err := request.Cookie(auth.sessionName)
	if err == nil {
		if err := auth.flow.Logout(request.Request.Context(), token); err != nil {
			log.Print("logout: delete user session failed")
			request.JSON(http.StatusInternalServerError, gin.H{"error": "logout unavailable"})
			return
		}
	}
	auth.setCookie(request, auth.sessionName, "", -1)
	request.Redirect(http.StatusSeeOther, auth.settings.LogoutURL)
}

func (auth authHandler) responseHeaders(request *gin.Context) {
	request.Header("Cache-Control", "no-store")
	request.Header("Referrer-Policy", "no-referrer")
	request.Writer.Header().Add("Vary", "Origin")
	if request.GetHeader("Origin") == auth.settings.FrontendURL {
		request.Header("Access-Control-Allow-Origin", auth.settings.FrontendURL)
		request.Header("Access-Control-Allow-Credentials", "true")
	}
	request.Next()
}

func (auth authHandler) setCookie(request *gin.Context, name, value string, maxAge int) {
	http.SetCookie(request.Writer, &http.Cookie{
		Name: name, Value: value, Path: "/", MaxAge: maxAge,
		HttpOnly: true, Secure: auth.secure, SameSite: http.SameSiteLaxMode,
	})
}

func currentUser(request *gin.Context, user model.User) {
	request.JSON(http.StatusOK, user)
}
