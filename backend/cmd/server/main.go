package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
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

	// Load configuration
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

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	appLogger.Info("Shutting down server...")

	// Give outstanding requests a deadline for completion
	ctx, cancel = context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		appLogger.Fatal("Server forced to shutdown", "error", err)
	}

	appLogger.Info("Server exited gracefully")
}

func createJiraClient(cfg *config.Config, logger logger.Logger) (*jira.Client, error) {
	tp := jira.BasicAuthTransport{
		Username: cfg.Jira.User,
		Password: cfg.Jira.APIToken,
	}

	// Create a new HTTP client with a timeout
	httpClient := tp.Client()
	httpClient.Timeout = time.Duration(cfg.Jira.Timeout) * time.Second

	// Create the Jira client with the custom HTTP client
	client, err := jira.NewClient(httpClient, "https://"+cfg.Jira.Host)
	if err != nil {
		return nil, err
	}

	logger.Info("Jira client created", "host", cfg.Jira.Host)
	return client, nil
}

func setupRouter(cfg *config.Config, handlers *handlers.JiraHandler, updatesHandlers *handlers.UpdatesHandler, logger logger.Logger) *gin.Engine {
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
	router.GET("/health", handlers.HealthCheck)
	router.GET("/debug/jira-fields", handlers.DebugJiraFields)

	// API routes
	api := router.Group("/api/v1")
	{
		// Jira endpoints
		jira := api.Group("/jira")
		{
			// Original endpoints
			jira.GET("/features", handlers.GetFeatures)
			jira.GET("/team-backlog", handlers.GetTeamBacklog)

			// Multi-user endpoints
			jira.GET("/users/backlogs", handlers.GetMultiUserBacklogs)
			jira.GET("/users/progress", handlers.GetAllUsersProgress)

			// Individual user endpoints
			user := jira.Group("/user/:username")
			{
				user.GET("/backlog", handlers.GetUserBacklog)
				user.GET("/activity", handlers.GetUserActivity)
			}
		}

		// Updates endpoints
		updates := api.Group("/updates")
		{
			updates.GET("", updatesHandlers.ListUpdates)
			updates.POST("", updatesHandlers.CreateUpdate)
			updates.GET("/worklogs", updatesHandlers.GetWorklogUpdates)
		}

		// Target endpoints (separate server entry variant)
		api.GET("/target", handlers.GetTarget)
		api.POST("/target/snapshot", handlers.StoreTargetSnapshot)
		api.GET("/target/snapshots", handlers.ListTargetSnapshots)
		api.GET("/target/snapshot/:type/:date", handlers.GetTargetSnapshot)
	}

	logger.Info("Router configured with all endpoints")
	return router
}
