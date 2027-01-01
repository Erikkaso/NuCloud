package main

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "nuclic.ufc.br/docs"
	"nuclic.ufc.br/internal/auth"
	"nuclic.ufc.br/internal/build"
	"nuclic.ufc.br/internal/config"
	"nuclic.ufc.br/internal/database"
	"nuclic.ufc.br/internal/middleware"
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
	if err := godotenv.Load(); err != nil {
		log.Printf("Erro ao carregar .env: %v", err)
	}

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	db, err := database.New(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("banco: %v", err)
	}

	if err := database.Migrate(db, &user.User{}); err != nil {
		log.Fatalf("migrate: %v", err)
	}

	jwtToken := auth.NewTokenService([]byte(cfg.SecretKey))
	authMiddleware := middleware.NewAuthMiddleware(jwtToken)

	userRepo := user.NewRepository(db)
	userService := user.NewService(userRepo, jwtToken)
	userHandler := user.NewHandler(userService)

	buildService := build.NewService(
		cfg.GitLabPipelineToken,
		cfg.GitLabProjectID,
	)
	buildHandler := build.NewHandler(buildService)

	router := gin.Default()

	// Do not trust forwarded client IP headers unless a proxy is configured.
	if err := router.SetTrustedProxies(nil); err != nil {
		log.Fatalf("trusted proxies: %v", err)
	}

	api := router.Group("/api/v1")

	protected := api.Group("")
	protected.Use(authMiddleware.RequireAuth)

	api.GET("/warmup", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "Started",
		})
	})

	userHandler.RegisterRoutes(api)
	buildHandler.RegisterRoutes(protected)

	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	if err := router.Run(":8080"); err != nil {
		log.Fatalf("servidor: %v", err)
	}
}
