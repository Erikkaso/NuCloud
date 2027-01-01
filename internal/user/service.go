package user

import (
	"context"
	"errors"
	"strconv"

	"nuclic.ufc.br/internal/auth"
)

type Repository interface {
	Create(
		ctx context.Context,
		name string,
		email string,
		password string,
		githubURL *string,
	) error

	FindByEmail(ctx context.Context, email string) (*User, error)
}

type TokenCreator interface {
	CreateToken(userID string) (string, error)
}

type Service struct {
	repo   Repository
	tokens TokenCreator
}

func NewService(repo Repository, tokens TokenCreator) *Service {
	return &Service{
		repo:   repo,
		tokens: tokens,
	}
}

func (s *Service) Login(
	ctx context.Context,
	email string,
	password string,
) (string, error) {
	user, err := s.repo.FindByEmail(ctx, email)
	if err != nil {
		return "", err
	}

	if err := auth.CheckPwd(user.Password, password); err != nil {
		return "", err
	}

	token, err := s.tokens.CreateToken(
		strconv.FormatUint(uint64(user.ID), 10),
	)
	if err != nil {
		return "", errors.New("credenciais inválidas")
	}

	return token, nil
}

func (s *Service) Register(
	ctx context.Context,
	name string,
	email string,
	password string,
	githubURL *string,
) error {
	hashedPassword, err := auth.CreateHashPwd(password)
	if err != nil {
		return err
	}

	return s.repo.Create(
		ctx,
		name,
		email,
		string(hashedPassword),
		githubURL,
	)
}
