package main

import (
	//"os"
	"log"
	"net/http"
	"os"
	//"gitlab.com/gitlab-org/api/client-go/v3"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"nuclic.ufc.br/src/core"
	"nuclic.ufc.br/src/controllers"
	"nuclic.ufc.br/src/services"
	"nuclic.ufc.br/src/db/repositories"
)


func main() {
	if err := godotenv.Load(); err != nil {log.Printf("Erro ao carregar .env: %v", err)}

  	db, err := database.New(os.Getenv("DB_URL"))
  	if err != nil { log.Fatalf("banco: %v", err) }
	if err := database.Migrate(db); err != nil { log.Fatalf("migrate: %v", err) }

	userRepo := repositories.NewUserRepository(db)
	userSvc  := services.NewUserService(userRepo)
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

