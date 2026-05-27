package auth

import "golang.org/x/crypto/bcrypt"

const bcryptCost = 12

func HashAPIKey(plainKey string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(plainKey), bcryptCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

func CompareAPIKey(hash, plainKey string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(plainKey)) == nil
}
