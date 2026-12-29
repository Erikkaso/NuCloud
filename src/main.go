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
	//"gitlab.com/gitlab-org/api/client-go/v3"
)


func main() {
	if err := godotenv.Load(); err != nil {log.Printf("Erro ao carregar .env: %v", err)}
	cfg, err := configs.Load(); if err != nil { log.Fatalf("config: %v", err) }
  	db, err := database.New(cfg.DatabaseURL); if err != nil { log.Fatalf("banco: %v", err) }
	if err := database.Migrate(db); err != nil { log.Fatalf("migrate: %v", err) }

	jwt_token := auth.NewTokenService([]byte(cfg.SecretKey))

	userRepo := repositories.NewUserRepository(db)
	userSvc  := services.NewUserService(userRepo, jwt_token)
	userCtl  := users.NewUserController(userSvc)


  	router := gin.Default()
  	api := router.Group("/api/v1")
  
  	api.GET("/warmup", func(c *gin.Context) {
	  c.JSON(http.StatusOK, gin.H{
		  "message": "Started",
        })
    })
	userCtl.RegisterRoutes(api)
  	router.Run(":8080")
}

