package main

import (
	"context"
	"net/http"
	"time"

	"jira-multi-user-api/internal/config"
	"jira-multi-user-api/internal/handlers"
	"jira-multi-user-api/internal/middleware"
	"jira-multi-user-api/internal/services"
	"jira-multi-user-api/pkg/logger"

	"github.com/andygrunwald/go-jira"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	// Initialize logger
	appLogger := logger.New()

	// Load configuration (includes .env overrides)
	cfg, err := config.Load()
	if err != nil {
		appLogger.Fatal("Failed to load configuration", "error", err)
	}
	if err := cfg.Validate(); err != nil {
		appLogger.Fatal("Invalid configuration", "error", err)
	}

	appLogger.Info("Configuration loaded successfully",
		"environment", cfg.Server.Environment,
		"users_count", len(cfg.Jira.Users))

	// Create Jira client
	jiraClient, err := createJiraClient(cfg, appLogger)
	if err != nil {
		appLogger.Fatal("Error creating Jira client", "error", err)
	}

	// Initialize services
	jiraService := services.NewJiraService(jiraClient, cfg, appLogger)
	updatesService := services.NewCSVUpdatesService("", appLogger)

	// Validate Jira connection
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := jiraService.ValidateConnection(ctx); err != nil {
		appLogger.Fatal("Failed to connect to Jira", "error", err)
	}
	appLogger.Info("Jira connection validated successfully")

	// Initialize handlers
	jiraHandlers := handlers.NewJiraHandler(jiraService, appLogger)
	updatesHandlers := handlers.NewUpdatesHandler(updatesService, jiraService, appLogger)

	// Setup router
	router := setupRouter(cfg, jiraHandlers, updatesHandlers, appLogger)

	// Setup server
	srv := &http.Server{
		Addr:    cfg.Server.Port,
		Handler: router,
	}

	// Start server in a goroutine
	go func() {
		appLogger.Info("Starting server", "port", cfg.Server.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			appLogger.Fatal("Failed to start server", "error", err)
		}
	}()

	// Block forever; in this simple entrypoint we'll rely on container/process manager to stop
	select {}
}

func createJiraClient(cfg *config.Config, logger logger.Logger) (*jira.Client, error) {
	tp := jira.BasicAuthTransport{
		Username: cfg.Jira.User,
		Password: cfg.Jira.APIToken,
	}

	client, err := jira.NewClient(tp.Client(), "https://"+cfg.Jira.Host)
	if err != nil {
		return nil, err
	}

	// Set timeout
	tp.Client().Timeout = time.Duration(cfg.Jira.Timeout) * time.Second

	logger.Info("Jira client created", "host", cfg.Jira.Host)
	return client, nil
}

func setupRouter(cfg *config.Config, jiraHandlers *handlers.JiraHandler, updatesHandlers *handlers.UpdatesHandler, logger logger.Logger) *gin.Engine {
	// Set Gin mode
	if cfg.Server.Environment == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.Default()

	// Global middleware
	router.Use(middleware.RequestLogger(logger))
	router.Use(middleware.ErrorHandler(logger))
	router.Use(cors.New(cors.Config{
		AllowOrigins:     cfg.CORS.AllowedOrigins,
		AllowMethods:     cfg.CORS.AllowedMethods,
		AllowHeaders:     cfg.CORS.AllowedHeaders,
		AllowCredentials: true,
	}))

	// Health check endpoint
	router.GET("/health", jiraHandlers.HealthCheck)
	router.GET("/debug/jira-fields", jiraHandlers.DebugJiraFields)

	// API routes
	api := router.Group("/api/v1")
	{
		// Jira endpoints
		jira := api.Group("/jira")
		{
			// Original endpoints (now powered by config-based queries in services)
			jira.GET("/features", jiraHandlers.GetFeatures)
			jira.GET("/team-backlog", jiraHandlers.GetTeamBacklog)
			jira.GET("/team-backlog-grouped", jiraHandlers.GetTeamBacklogGrouped)

			// Multi-user endpoints
			jira.GET("/users/backlogs", jiraHandlers.GetMultiUserBacklogs)
			jira.GET("/users/progress", jiraHandlers.GetAllUsersProgress)

			// Individual user endpoints
			user := jira.Group("/user/:username")
			{
				user.GET("/backlog", jiraHandlers.GetUserBacklog)
				user.GET("/activity", jiraHandlers.GetUserActivity)
			}
		}

		// Updates endpoints
		api.POST("/updates", updatesHandlers.CreateUpdate)
		api.GET("/updates", updatesHandlers.ListUpdates)
		api.GET("/updates/worklogs", updatesHandlers.GetWorklogUpdates)

        // Target endpoints
        api.GET("/target", jiraHandlers.GetTarget)
        api.POST("/target/snapshot", jiraHandlers.StoreTargetSnapshot)
        api.GET("/target/snapshots", jiraHandlers.ListTargetSnapshots)
        api.GET("/target/snapshot/:type/:date", jiraHandlers.GetTargetSnapshot)
	}

	logger.Info("Router configured with all endpoints")
	return router
}