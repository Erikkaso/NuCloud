package database

import (
  	"fmt"
  	"gorm.io/driver/postgres"
  	"gorm.io/gorm"
	"nuclic.ufc.br/src/db/models"
)



func New(db_url string) (*gorm.DB, error){
	db, err := gorm.Open(postgres.Open(db_url), &gorm.Config{})
  	if err != nil {
		return nil, fmt.Errorf("abrir banco: %w", err)
	}
	return db, nil
}

func Migrate(db *gorm.DB) error {
    return db.AutoMigrate(&models.User{})
}