package controllers

import (
	"context"
	"errors"
	"github.com/gin-gonic/gin"
	"log"
	"net/http"
	"nuclic.ufc.br/internal/dtos"
	"nuclic.ufc.br/internal/services"
)

type BuildService interface {
	BuildApplication(ctx context.Context, repo_url string) error
}
type BuildController struct{ svc BuildService }

func NewBuildController(svc BuildService) *BuildController { return &BuildController{svc: svc} }

// build godoc
//
//	@Summary	Dispara o build de um repositório
//	@Tags		build
//	@Param		request	body		dtos.BuildRequest	true	"Repositório"
//	@Success	200
//	@Failure	400,401,502	{object}	dtos.ErrorResponse
//	@Security	BearerAuth
//	@Router		/build [post]
func (h *BuildController) build(c *gin.Context) {
	var req dtos.BuildRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "link invalido"})
		return
	}
	err := h.svc.BuildApplication(c.Request.Context(), req.RepoUrl)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrInvalidRepoURL):
			c.JSON(http.StatusBadRequest, gin.H{"error": "URL de repositório inválida"})
		case errors.Is(err, services.ErrPipeline):
			log.Printf("build: %v", err)
			c.JSON(http.StatusBadGateway, gin.H{"error": "não foi possível iniciar o build"})
		default:
			log.Printf("build: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "erro interno"})
		}
		return
	}
	c.JSON(200, gin.H{"message": "build iniciado"})
}

func (h *BuildController) RegisterRoutes(router *gin.RouterGroup) {
	router.POST("/build", h.build)
}
