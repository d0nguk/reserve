package utils

import (
	"strings"
	"time"

	"golang.org/x/exp/rand"
)

func generateRandomString(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyz0123456789"
	var seededRand *rand.Rand = rand.New(rand.NewSource(uint64(time.Now().UnixNano())))

	b := make([]byte, length)
	for i := range b {
		b[i] = charset[seededRand.Intn(len(charset))]
	}
	return strings.ToUpper(string(b))
}

func GenerateRandomId() string {
	randomStringArray := []string{}

	length := 6

	for i := 1; i <= length; i++ {
		randomStringArray = append(randomStringArray, generateRandomString(length))
	}

	return strings.Join(randomStringArray, "-")
}
