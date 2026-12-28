package services

import "context"
import "nuclic.ufc.br/src/db/models"
import "golang.org/x/crypto/bcrypt"
import "errors"

const bcryptCost  = 12

type UserRepository interface {
    Create(ctx context.Context, name string, email string, password string, github_url *string) error
    FindByEmail(ctx context.Context, email string) (*models.User, error)
}
type UserService struct{ repo UserRepository }  
func  NewUserService(repo UserRepository) *UserService { return &UserService{repo: repo} }


func (s *UserService) LoginService(ctx context.Context, email string, password string) (*models.User, error){
	user, err := s.repo.FindByEmail(ctx, email); if err != nil {return nil, err}
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); if err != nil {return nil, errors.New("credenciais inválidas")}
	return user, nil
}

func (s *UserService) RegisterService(ctx context.Context, name string, email string, password string, github_url *string) error{
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcryptCost)
	if err != nil {return err}
	return s.repo.Create(ctx, name, email, string(hashedPassword), github_url)
}