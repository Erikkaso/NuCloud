package controllers

import (
	"context"
	"github.com/gin-gonic/gin"
	"net/http"
	"nuclic.ufc.br/internal/dtos"
)

type UserService interface {
	LoginService(ctx context.Context, email string, password string) (string, error)
	RegisterService(ctx context.Context, name string, email string, password string, github_url *string) error
}
type UserController struct{ svc UserService }

func NewUserController(svc UserService) *UserController { return &UserController{svc: svc} }

// login godoc
//
//	@Summary	Faz login
//	@Tags		auth
//	@Param		request	body		dtos.LoginRequest	true	"Credenciais"
//	@Success	200		{object}	map[string]string
//	@Failure	400,401	{object}	map[string]string
//	@Router		/auth/login [post]
func (h *UserController) login(c *gin.Context) {
	var req dtos.LoginRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "dados inválidos"})
		return
	}

	token, err := h.svc.LoginService(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "credenciais inválidas"})
		return
	}
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie("Authorization", token, 3600*24*7, "", "", false, true)
	c.JSON(http.StatusOK, gin.H{"message": "Acesso Liberado!"})
}

// register godoc
//
//	@Summary	Cadastra um usuário
//	@Tags		auth
//	@Param		request	body		dtos.RegisterRequest	true	"Dados do usuário"
//	@Success	201		{object}	map[string]string
//	@Failure	400		{object}	map[string]string
//	@Router		/auth/register [post]
func (h *UserController) register(c *gin.Context) {
	var req dtos.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "dados inválidos"})
		return
	}

	if err := h.svc.RegisterService(c.Request.Context(), req.Name, req.Email, req.Password, req.GithubURL); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "falha no cadastro"})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"message": "Usuário Criado!"})
}

func (h *UserController) RegisterRoutes(router *gin.RouterGroup) {
	router.POST("/auth/login", h.login)
	router.POST("/auth/register", h.register)
}
