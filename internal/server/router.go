package server

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "nuclic.ufc.br/docs"
	"nuclic.ufc.br/internal/build"
	"nuclic.ufc.br/internal/user"
)

func NewRouter(
	userHandler *user.Handler,
	buildHandler *build.Handler,
	authMiddleware gin.HandlerFunc,
) (*gin.Engine, error) {
	router := gin.Default()

	// Do not trust forwarded client IP headers unless a proxy is configured.
	if err := router.SetTrustedProxies(nil); err != nil {
		return nil, fmt.Errorf("configure trusted proxies: %w", err)
	}

	api := router.Group("/api/v1")

	protected := api.Group("")
	protected.Use(authMiddleware)

	api.GET("/warmup", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "Started",
		})
	})

	userHandler.RegisterRoutes(api)
	buildHandler.RegisterRoutes(protected)

	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	return router, nil
}
