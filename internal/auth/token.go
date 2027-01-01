package auth

import (
	"errors"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type TokenService struct{ secretKey []byte }

func NewTokenService(secretKey []byte) *TokenService {
	return &TokenService{secretKey: secretKey}
}

func (t *TokenService) CreateToken(user_id string) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256,
		jwt.MapClaims{
			"sub":        user_id,
			"exp":        time.Now().Add(time.Hour * 24).Unix(),
			"iat":        time.Now().Unix(),
			"token_type": "access",
		})
	tokenString, err := token.SignedString(t.secretKey)
	if err != nil {
		return "", err
	}

	return tokenString, nil
}

func (t *TokenService) VerifyToken(tokenString string) (uint, error) {
	token, err := jwt.Parse(
		tokenString,
		func(token *jwt.Token) (any, error) {
			return t.secretKey, nil
		},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithExpirationRequired(),
	)
	if err != nil {
		return 0, err
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return 0, errors.New("token invalido")
	}

	if claims["token_type"] != "access" {
		return 0, errors.New("token invalido")
	}

	sub, err := claims.GetSubject()
	if err != nil {
		return 0, err
	}

	id, err := strconv.ParseUint(sub, 10, strconv.IntSize)
	if err != nil {
		return 0, err
	}

	return uint(id), nil
}
