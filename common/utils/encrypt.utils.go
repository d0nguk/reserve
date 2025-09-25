package utils

import "golang.org/x/crypto/bcrypt"

const (
	minCost     int = 4
	maxCost     int = 31
	defaultCost int = 10
)

func EncryptString(source string) (string, error) {
	p, err := bcrypt.GenerateFromPassword([]byte(source), defaultCost)

	return string(p), err
}

func CompareString(hash string, origin string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(origin)) == nil
}
