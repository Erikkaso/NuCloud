package main

import (
	//"os"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	_ "nuclic.ufc.br/docs"
	"nuclic.ufc.br/internal/auth"
	"nuclic.ufc.br/internal/controllers"
	"nuclic.ufc.br/internal/core"
	"nuclic.ufc.br/internal/db"
	"nuclic.ufc.br/internal/db/repositories"
	"nuclic.ufc.br/internal/middleware"
	"nuclic.ufc.br/internal/services"
)

// @title                       NuCloud API
// @version                     1.0
// @BasePath                    /api/v1
// @securityDefinitions.apikey  BearerAuth
// @in                          header
// @name                        Authorization
// @accept   					json
// @produce  					json

func main() {
	if err := godotenv.Load(); err != nil {
		log.Printf("Erro ao carregar .env: %v", err)
	}
	cfg, err := configs.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}
	db, err := database.New(cfg.DB_URL)
	if err != nil {
		log.Fatalf("banco: %v", err)
	}
	if err := database.Migrate(db); err != nil {
		log.Fatalf("migrate: %v", err)
	}

	jwt_token := auth.NewTokenService([]byte(cfg.SECRET_KEY))
	authMw := middleware.NewAuthMiddleware(jwt_token)

	userRepo := repositories.NewUserRepository(db)
	userSvc := services.NewUserService(userRepo, jwt_token)
	userCtl := controllers.NewUserController(userSvc)

	buildSvc := services.NewBuildService(cfg.GITLAB_CLIENT_TOKEN, cfg.GITLAB_PIPELINE_TOKEN, cfg.PROJECT_ID)
	buildCtl := controllers.NewBuildController(buildSvc)

	router := gin.Default()
	api := router.Group("/api/v1")
	protected := api.Group("")
	protected.Use(authMw.RequireAuth)

	api.GET("/warmup", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "Started",
		})
	})
	userCtl.RegisterRoutes(api)
	buildCtl.RegisterRoutes(protected)

	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	if err := router.Run(":8080"); err != nil {
		log.Fatalf("servidor: %v", err)
	}
}
