package utils

import "golang.org/x/crypto/bcrypt"

//Hash Password
func HashPassword(password string) (string, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err //return err when there is an error (error in the HashPassword function)
	}

	return string(hashedPassword), nil //return nil when its successful
}

//Compare Password
func ComparePassword(plainPassword, hashPassword string) error {
	err := bcrypt.CompareHashAndPassword([]byte(hashPassword), []byte(plainPassword))
	if err != nil {
		return err
	}
	return nil
}
