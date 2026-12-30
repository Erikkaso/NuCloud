package main

import (
	//"os"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"nuclic.ufc.br/src/auth"
	"nuclic.ufc.br/src/controllers"
	"nuclic.ufc.br/src/core"
	"nuclic.ufc.br/src/db"
	"nuclic.ufc.br/src/db/repositories"
	"nuclic.ufc.br/src/services"
	"nuclic.ufc.br/src/middleware"
)


func main() {
	if err := godotenv.Load(); err != nil {log.Printf("Erro ao carregar .env: %v", err)}
	cfg, err := configs.Load(); if err != nil { log.Fatalf("config: %v", err) }
  	db, err := database.New(cfg.DB_URL); if err != nil { log.Fatalf("banco: %v", err) }
	if err := database.Migrate(db); err != nil { log.Fatalf("migrate: %v", err) }

	jwt_token := auth.NewTokenService([]byte(cfg.SECRET_KEY))
	authMw := middleware.NewAuthMiddleware(jwt_token)

	userRepo := repositories.NewUserRepository(db)
	userSvc  := services.NewUserService(userRepo, jwt_token)
	userCtl  := controllers.NewUserController(userSvc)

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
  	router.Run(":8080")
}

