package handler

import (
	"context"
	"log"
	"net/http"

	"backend/internal/middleware"
	"backend/internal/model"

	"github.com/gin-gonic/gin"
)

type groupLister interface {
	List(ctx context.Context, user model.User) ([]model.Group, error)
}

func RegisterGroups(router *gin.Engine, sessions authSessions, groups groupLister, settings AuthSettings) {
	auth := newAuthHandler(settings)
	routes := router.Group("", auth.responseHeaders)
	routes.GET("/groups", middleware.RequireSession(sessions, auth.sessionName, func(request *gin.Context, user model.User) {
		visibleGroups, err := groups.List(request.Request.Context(), user)
		if err != nil {
			log.Print("list groups: database query failed")
			request.JSON(http.StatusInternalServerError, gin.H{"error": "group lookup failed"})
			return
		}
		request.JSON(http.StatusOK, visibleGroups)
	}))
}

type groupSyncer interface {
	Sync(ctx context.Context) (int, error)
}

func RegisterGroupSync(router *gin.Engine, sessions authSessions, catalog groupSyncer, settings AuthSettings) {
	auth := newAuthHandler(settings)
	routes := router.Group("", auth.responseHeaders)
	routes.POST("/groups/sync", middleware.RequireSession(sessions, auth.sessionName, func(request *gin.Context, user model.User) {
		origin := request.GetHeader("Origin")
		if user.Role != model.RoleAdmin || (origin != settings.APIOrigin && origin != settings.FrontendURL) {
			request.JSON(http.StatusForbidden, gin.H{"error": "access denied"})
			return
		}
		count, err := catalog.Sync(request.Request.Context())
		if err != nil {
			log.Printf("sync groups: %v", err)
			request.JSON(http.StatusInternalServerError, gin.H{"error": "group synchronization failed"})
			return
		}
		request.JSON(http.StatusOK, gin.H{"count": count})
	}))
}
