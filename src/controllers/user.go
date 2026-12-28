package users

import (
	"net/http"
	"github.com/gin-gonic/gin"
	"nuclic.ufc.br/src/dtos"
	"context"
	"nuclic.ufc.br/src/db/models"
)

type UserService interface {
	LoginService(ctx context.Context, email string, password string) (*models.User, error)
	RegisterService(ctx context.Context, name string, email string, password string, github_url *string) error
}

type UserController struct{ svc UserService }
func NewUserController(svc UserService) *UserController { return &UserController{svc: svc} }

func (h *UserController) login(c *gin.Context) {
	var req dtos.LoginRequest

	if err := c.ShouldBindJSON(&req); err != nil {c.JSON(http.StatusBadRequest, gin.H{"error": "dados inválidos"}); return}

	user, err := h.svc.LoginService(c.Request.Context(), req.Email, req.Password); if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "credenciais inválidas"})
		return
	}
 	c.JSON(http.StatusOK, dtos.UserResponse{ID: user.ID, Name: user.Name, Email: user.Email})
}

func (h *UserController) register(c *gin.Context) {
	var req dtos.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {c.JSON(http.StatusBadRequest, gin.H{"error": "dados inválidos"}); return}
	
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