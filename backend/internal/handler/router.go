package handler

import (
	"context"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

type healthChecker interface {
	Check(ctx context.Context) error
}

func NewRouter(health healthChecker) *gin.Engine {
	router := gin.New()
	router.GET("/health", func(request *gin.Context) {
		if err := health.Check(request.Request.Context()); err != nil {
			log.Print("health check: database unavailable")
			request.JSON(http.StatusServiceUnavailable, gin.H{"status": "unavailable"})
			return
		}
		request.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	return router
}
