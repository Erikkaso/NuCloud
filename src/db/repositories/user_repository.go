package repositories

import "context"
import "nuclic.ufc.br/src/db/models"
import "gorm.io/gorm"

type UserRepository struct{ db *gorm.DB }
func NewUserRepository(db *gorm.DB) *UserRepository { return &UserRepository{db: db} }

func (r *UserRepository) Create(ctx context.Context,name string, email string, password string, github_url *string) error {
    u := &models.User{Name: name, Email: email, Password: password, GithubUrl: github_url}
    return r.db.WithContext(ctx).Create(u).Error
}

func (r *UserRepository) FindByEmail(ctx context.Context, email string) (*models.User, error) {
    var u models.User
    if err := r.db.WithContext(ctx).Where("email = ?", email).First(&u).Error; err != nil {return nil, err}
    return &u, nil
}