package services

import (
	"context"
	"errors"
	"nuclic.ufc.br/internal/auth"
	"nuclic.ufc.br/internal/db/models"
	"strconv"
)

type UserRepository interface {
	Create(ctx context.Context, name string, email string, password string, github_url *string) error
	FindByEmail(ctx context.Context, email string) (*models.User, error)
}
type TokenCreator interface {
	CreateToken(userID string) (string, error)
}
type UserService struct {
	repo   UserRepository
	tokens TokenCreator
}

func NewUserService(repo UserRepository, tokens TokenCreator) *UserService {
	return &UserService{repo: repo, tokens: tokens}
}

func (s *UserService) LoginService(ctx context.Context, email string, password string) (string, error) {
	user, err := s.repo.FindByEmail(ctx, email)
	if err != nil {
		return "", err
	}
	err = auth.CheckPwd(user.Password, password)
	if err != nil {
		return "", err
	}

	jwt_token, err := s.tokens.CreateToken(strconv.FormatUint(uint64(user.ID), 10))
	if err != nil {
		return "", errors.New("credenciais inválidas")
	}

	return jwt_token, nil
}

func (s *UserService) RegisterService(ctx context.Context, name string, email string, password string, github_url *string) error {
	hashedPassword, err := auth.CreateHashPwd(password)
	if err != nil {
		return err
	}
	return s.repo.Create(ctx, name, email, string(hashedPassword), github_url)
}
