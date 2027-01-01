package user

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
)

type UserService interface {
	Login(ctx context.Context, email, password string) (string, error)

	Register(
		ctx context.Context,
		name string,
		email string,
		password string,
		githubURL *string,
	) error
}

type Handler struct {
	svc UserService
}

func NewHandler(svc UserService) *Handler {
	return &Handler{svc: svc}
}

// login godoc
//
// @Summary Faz login
// @Tags auth
// @Param request body LoginRequest true "Credenciais"
// @Success 200 {object} map[string]string
// @Failure 400,401 {object} map[string]string
// @Router /auth/login [post]
func (h *Handler) login(c *gin.Context) {
	var req LoginRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "dados inválidos",
		})
		return
	}

	token, err := h.svc.Login(
		c.Request.Context(),
		req.Email,
		req.Password,
	)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "credenciais inválidas",
		})
		return
	}

	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(
		"Authorization",
		token,
		3600*24*7,
		"",
		"",
		false,
		true,
	)

	c.JSON(http.StatusOK, gin.H{
		"message": "Acesso Liberado!",
	})
}

// register godoc
//
// @Summary Cadastra um usuário
// @Tags auth
// @Param request body RegisterRequest true "Dados do usuário"
// @Success 201 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Router /auth/register [post]
func (h *Handler) register(c *gin.Context) {
	var req RegisterRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "dados inválidos",
		})
		return
	}

	if err := h.svc.Register(
		c.Request.Context(),
		req.Name,
		req.Email,
		req.Password,
		req.GitHubURL,
	); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "falha no cadastro",
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Usuário Criado!",
	})
}

func (h *Handler) RegisterRoutes(router *gin.RouterGroup) {
	router.POST("/auth/login", h.login)
	router.POST("/auth/register", h.register)
}
