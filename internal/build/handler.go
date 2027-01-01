package build

import (
	"context"
	"errors"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

type BuildService interface {
	BuildApplication(ctx context.Context, repoURL string) error
}

type Handler struct {
	svc BuildService
}

func NewHandler(svc BuildService) *Handler {
	return &Handler{svc: svc}
}

// build godoc
//
// @Summary Dispara o build de um repositório
// @Tags build
// @Param request body BuildRequest true "Repositório"
// @Success 200
// @Failure 400,401,502 {object} ErrorResponse
// @Security BearerAuth
// @Router /build [post]
func (h *Handler) build(c *gin.Context) {
	var req BuildRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "link invalido",
		})
		return
	}

	err := h.svc.BuildApplication(
		c.Request.Context(),
		req.RepoURL,
	)
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidRepoURL):
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "URL de repositório inválida",
			})

		case errors.Is(err, ErrPipeline):
			log.Printf("build: %v", err)
			c.JSON(http.StatusBadGateway, gin.H{
				"error": "não foi possível iniciar o build",
			})

		default:
			log.Printf("build: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "erro interno",
			})
		}

		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "build iniciado",
	})
}

func (h *Handler) RegisterRoutes(router *gin.RouterGroup) {
	router.POST("/build", h.build)
}
