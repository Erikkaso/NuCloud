package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"

	"nuclic.ufc.br/internal/auth"
	"nuclic.ufc.br/internal/build"
	"nuclic.ufc.br/internal/config"
	"nuclic.ufc.br/internal/database"
	"nuclic.ufc.br/internal/middleware"
	"nuclic.ufc.br/internal/server"
	"nuclic.ufc.br/internal/user"
)

// @title                       NuCloud API
// @version                     1.0
// @BasePath                    /api/v1
// @securityDefinitions.apikey  BearerAuth
// @in                          header
// @name                        Authorization
// @accept                      json
// @produce                     json

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	if err := godotenv.Load(); err != nil {
		log.Printf("Erro ao carregar .env: %v", err)
	}

	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("config: %w", err)
	}

	db, err := database.New(cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("banco: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("database connection: %w", err)
	}

	defer func() {
		if err := sqlDB.Close(); err != nil {
			log.Printf("database close: %v", err)
		}
	}()

	if err := database.Migrate(db, &user.User{}); err != nil {
		return fmt.Errorf("migrate: %w", err)
	}

	// Authentication dependencies.
	jwtToken := auth.NewTokenService([]byte(cfg.SecretKey))
	authMiddleware := middleware.NewAuthMiddleware(jwtToken)

	// User dependencies.
	userRepo := user.NewRepository(db)
	userService := user.NewService(userRepo, jwtToken)
	userHandler := user.NewHandler(userService)

	// Build dependencies.
	buildService := build.NewService(
		cfg.GitLabPipelineToken,
		cfg.GitLabProjectID,
	)
	buildHandler := build.NewHandler(buildService)

	// HTTP router.
	router, err := server.NewRouter(
		userHandler,
		buildHandler,
		authMiddleware.RequireAuth,
	)
	if err != nil {
		return fmt.Errorf("router: %w", err)
	}

	// HTTP server.
	httpServer := server.NewHTTPServer(cfg.HTTPAddr, router)

	// Graceful shutdown.
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	serverErrors := make(chan error, 1)

	go func() {
		log.Printf("HTTP server listening on %s", cfg.HTTPAddr)
		serverErrors <- httpServer.ListenAndServe()
	}()

	select {
	case err := <-serverErrors:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("HTTP server: %w", err)
		}

	case <-ctx.Done():
		log.Println("Shutting down HTTP server...")

		shutdownCtx, cancel := context.WithTimeout(
			context.Background(),
			10*time.Second,
		)
		defer cancel()

		if err := httpServer.Shutdown(shutdownCtx); err != nil {
			_ = httpServer.Close()
			return fmt.Errorf("HTTP server shutdown: %w", err)
		}

		if err := <-serverErrors; err != nil &&
			!errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("HTTP server: %w", err)
		}

		log.Println("HTTP server stopped")
	}

	return nil
}
