package middleware

import (
	"context"
	"errors"
	"log"
	"net/http"

	"backend/internal/model"

	"github.com/gin-gonic/gin"
)

type sessionReader interface {
	SessionUser(ctx context.Context, token string) (model.User, error)
}

func RequireSession(sessions sessionReader, cookieName string, next func(*gin.Context, model.User)) gin.HandlerFunc {
	return func(request *gin.Context) {
		token, err := request.Cookie(cookieName)
		if err != nil {
			request.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "authentication required"})
			return
		}
		user, err := sessions.SessionUser(request.Request.Context(), token)
		if errors.Is(err, model.ErrSessionNotFound) {
			request.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "authentication required"})
			return
		}
		if err != nil {
			log.Print("load user session: database query failed")
			request.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "session lookup failed"})
			return
		}
		next(request, user)
	}
}
