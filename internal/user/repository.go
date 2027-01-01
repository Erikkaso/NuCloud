package user

import (
	"context"

	"gorm.io/gorm"
)

type GORMRepository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *GORMRepository {
	return &GORMRepository{db: db}
}

func (r *GORMRepository) Create(
	ctx context.Context,
	name string,
	email string,
	password string,
	githubURL *string,
) error {
	u := &User{
		Name:      name,
		Email:     email,
		Password:  password,
		GitHubURL: githubURL,
	}

	return r.db.WithContext(ctx).Create(u).Error
}

func (r *GORMRepository) FindByEmail(
	ctx context.Context,
	email string,
) (*User, error) {
	var u User

	if err := r.db.WithContext(ctx).
		Where("email = ?", email).
		First(&u).Error; err != nil {
		return nil, err
	}

	return &u, nil
}
