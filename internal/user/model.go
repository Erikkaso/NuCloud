package user

import "gorm.io/gorm"

type User struct {
	gorm.Model

	Name      string
	Email     string  `gorm:"not null;uniqueIndex"`
	Password  string  `gorm:"not null"`
	GitHubURL *string `gorm:"column:github_url"`
}
