package middleware

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"strings"
)

type TokenVerifier interface {
	VerifyToken(tokenString string) (uint, error)
}
type AuthMiddleware struct{ tokenFunc TokenVerifier }

func NewAuthMiddleware(token TokenVerifier) *AuthMiddleware { return &AuthMiddleware{tokenFunc: token} }

func (a *AuthMiddleware) RequireAuth(c *gin.Context) {
	token, ok := strings.CutPrefix(c.GetHeader("Authorization"), "Bearer ")
	if !ok {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "não autenticado"})
		return
	}
	id, err := a.tokenFunc.VerifyToken(token)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "não autenticado"})
		return
	}
	c.Set("userID", id)
	c.Next()
}
