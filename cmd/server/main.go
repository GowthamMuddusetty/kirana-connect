package main

import (
	"errors"
	"fmt"

	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/GowthamMuddusetty/kirana-connect/cors"
	"github.com/GowthamMuddusetty/kirana-connect/internal/config"
	"github.com/GowthamMuddusetty/kirana-connect/internal/database"
	"github.com/GowthamMuddusetty/kirana-connect/internal/handler"
	"github.com/GowthamMuddusetty/kirana-connect/internal/infra"
	"github.com/GowthamMuddusetty/kirana-connect/internal/middleware"
	grocerylist "github.com/GowthamMuddusetty/kirana-connect/internal/repo/grocery_list"
	refreshtokenrepo "github.com/GowthamMuddusetty/kirana-connect/internal/repo/refresh_token"
	sessionrepo "github.com/GowthamMuddusetty/kirana-connect/internal/repo/session"
	userrepo "github.com/GowthamMuddusetty/kirana-connect/internal/repo/user"
	grocery_service "github.com/GowthamMuddusetty/kirana-connect/internal/service/grocery_list"
	user_service "github.com/GowthamMuddusetty/kirana-connect/internal/service/user"
	"github.com/GowthamMuddusetty/kirana-connect/internal/swaggerui"
	"github.com/GowthamMuddusetty/kirana-connect/migrations"
	"github.com/GowthamMuddusetty/kirana-connect/pkg/logger"

	"github.com/gin-gonic/gin"
)

func main() {
	// Centralized application error handling.
	if err := run(); err != nil {
		logger.Logger.Fatalf("Application failed: %v", err)
	}
}

// Handles application startup and returns errors to main.
func run() (runErr error) {
	// Load and validate application configuration.
	if _, err := config.LoadConfig(); err != nil {
		return fmt.Errorf("loading configuration: %w", err)
	}

	// Initialize the PostgreSQL database connection.
	if err := database.Connect(); err != nil {
		return fmt.Errorf("connecting to database: %w", err)
	}

	// Close the database pool when the application exits run().
	// Preserve both the original error and any cleanup error.
	defer func() {
		if err := database.GetClient().Close(); err != nil {
			runErr = errors.Join(
				runErr,
				fmt.Errorf("closing database pool: %w", err),
			)
		}
	}()

	// Stop application startup if database migrations fail.
	if err := migrations.RunMigrations(); err != nil {
		return fmt.Errorf("running database migrations: %w", err)
	}

	logger.Logger.Info("All migrations applied successfully")

	// Initialize the HTTP router.
	router, err := newRouter()
	if err != nil {
		return err
	}

	router.Use(middleware.RequestIDMiddleware())

	// Configure CORS and Swagger.
	cors.ApplyCORS(router, config.Config.BrowserOrigin)
	swaggerui.Register(router, config.Config.SwaggerEnabled)

	// Initialize repositories.
	userRepo := &userrepo.UserRepository{DB: database.GetClient()}
	groceryRepo := &grocerylist.GroceryRepository{DB: database.GetClient()}
	refreshTokenRepo := refreshtokenrepo.NewRepository(database.GetClient())
	sessionRepo := sessionrepo.NewRepository(database.GetClient())

	// Initialize the transaction manager.
	txManager := infra.NewTransactionManager(database.GetClient())

	// Initialize services.
	userService := user_service.NewUserService(
		userRepo,
		refreshTokenRepo,
		sessionRepo,
		txManager,
	)

	groceryService := grocery_service.NewGroceryListService(
		groceryRepo,
		txManager,
	)

	// Initialize handlers.
	groceryHandler := handler.NewGroceryHandler(groceryService)
	userHandler := handler.NewUserHandler(userService)

	// Register application routes.
	handler.SetupRoutes(
		router,
		groceryHandler,
		userHandler,
		userRepo,
		sessionRepo,
	)

	// Configure the HTTP server.
	server := &http.Server{
		Addr:    ":" + config.Config.AppPort,
		Handler: router,
	}

	// Listen for Ctrl+C and Docker termination signals.
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	// Capture server execution errors.
	serverErr := make(chan error, 1)

	// Start the HTTP server without blocking shutdown handling.
	go func() {
		logger.Logger.Infof(
			"Starting KiranaConnect API Server on %s",
			server.Addr,
		)

		serverErr <- server.ListenAndServe()
	}()

	select {
	case err := <-serverErr:
		if !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("running API server: %w", err)
		}

	case <-ctx.Done():
		logger.Logger.Info("Shutdown signal received")

		// Allow active requests up to 10 seconds to finish.
		shutdownCtx, cancel := context.WithTimeout(
			context.Background(), 10*time.Second,
		)
		defer cancel()

		if err := server.Shutdown(shutdownCtx); err != nil {
			// Force close if graceful shutdown fails.
			return errors.Join(
				fmt.Errorf("shutting down HTTP server: %w", err),
				server.Close(),
			)
		}

		// Verify the server has stopped successfully.
		if err := <-serverErr; !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("stopping HTTP server: %w", err)
		}

		logger.Logger.Info("HTTP server stopped successfully")
	}

	return nil
}

func newRouter() (*gin.Engine, error) {
	router := gin.New()
	// Log the route template only. Avoid raw URLs, headers and panic payloads.
	router.Use(func(c *gin.Context) {
		start := time.Now()
		c.Next()
		logger.WithRequest(c).Infow("http request", "method", c.Request.Method,
			"route", c.FullPath(), "status", c.Writer.Status(), "duration", time.Since(start))
	}, gin.CustomRecoveryWithWriter(nil, func(c *gin.Context, _ any) {
		logger.WithRequest(c).Errorw("request panic", "route", c.FullPath())
		c.AbortWithStatus(http.StatusInternalServerError)
	}))
	// Direct connections only. Configure explicit proxy CIDRs before adding a load balancer.
	if err := router.SetTrustedProxies(nil); err != nil {
		return nil, fmt.Errorf("configuring trusted proxies: %w", err)
	}
	return router, nil
}
