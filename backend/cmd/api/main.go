package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"

	"backend/internal/config"
	"backend/internal/handler"
	"backend/internal/keycloak"
	"backend/internal/repository"
	"backend/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

const readHeaderTimeout = 5 * time.Second

func main() {
	if err := run(context.Background()); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context) error {
	settings, err := config.Load()
	if err != nil {
		return err
	}

	pool, err := repository.OpenPostgres(ctx, settings.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	health := service.NewHealth(pool)
	if err := health.Check(ctx); err != nil {
		return fmt.Errorf("start api: %w", err)
	}

	router := handler.NewRouter(health)
	if settings.Keycloak != nil {
		registerAuth(router, pool, *settings.Keycloak)
	}
	server := http.Server{
		Addr:              settings.ListenAddress,
		Handler:           router,
		ReadHeaderTimeout: readHeaderTimeout,
	}
	log.Printf("api listening on %s", settings.ListenAddress)
	if err := server.ListenAndServe(); err != nil {
		return fmt.Errorf("serve api: %w", err)
	}
	return nil
}

func registerAuth(router *gin.Engine, pool *pgxpool.Pool, settings config.Keycloak) {
	provider := keycloak.NewClient(
		settings.IssuerURL, settings.BackchannelURL, settings.ClientID, settings.ClientSecret, settings.APIOrigin+handler.CallbackPath,
		settings.LegacyRegistration,
	)
	auth := service.NewAuth(provider, repository.NewAuth(pool, settings.GroupsRootID != ""), service.RoleGroups{
		Admin: settings.AdminGroup, Teacher: settings.TeacherGroup, Student: settings.StudentGroup,
	})
	authSettings := handler.AuthSettings{
		APIOrigin: settings.APIOrigin, FrontendURL: settings.FrontendURL, LogoutURL: provider.LogoutURL(settings.FrontendURL),
		DisableRegistration: settings.DisableRegistration,
	}
	handler.RegisterAuth(router, auth, auth, authSettings)
	groupRepository := repository.NewGroups(pool)
	handler.RegisterGroups(router, auth, service.NewGroups(groupRepository), authSettings)
	if settings.GroupsRootID != "" {
		catalog := service.NewGroupCatalog(provider, groupRepository, settings.GroupsRootID)
		handler.RegisterGroupSync(router, auth, catalog, authSettings)
	}
}
