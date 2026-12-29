package auth

import "golang.org/x/crypto/bcrypt"

const bcryptCost  = 12

func CheckPwd(hash_password, text_password string) error {
	return bcrypt.CompareHashAndPassword([]byte(hash_password), []byte(text_password))
}

func CreateHashPwd(text_password string) ([]byte, error) {
	return bcrypt.GenerateFromPassword([]byte(text_password), bcryptCost)
}