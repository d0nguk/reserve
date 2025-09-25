package utils

import (
	"fmt"
	"strings"
	"time"

	jwt "github.com/dgrijalva/jwt-go"
	"github.com/gin-gonic/gin"
)

func generateToken(payload map[string]interface{}) *jwt.Token {
	env, _ := LoadEnv()
	expiredHour := env.Token.Expired
	duration := time.Hour * time.Duration(expiredHour)
	expired := time.Now().Add(duration).Format(time.RFC3339)

	jwtClaim := jwt.MapClaims(payload)
	jwtClaim["expired"] = expired

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwtClaim)

	return token
}

func encryptToken(token *jwt.Token) string {
	env, _ := LoadEnv()
	jwtSecret := env.Token.Secret

	tokenString, _ := token.SignedString([]byte(jwtSecret))

	return tokenString
}

func decryptToken(tokenString string) (jwt.MapClaims, error) {
	token, parseErr := parseToken(tokenString)
	if parseErr != nil {
		return nil, parseErr
	}

	payload, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		fmt.Println("unable to parse claims")
		return nil, fmt.Errorf("잘못된 요청입니다")
	}

	return payload, nil
}

func parseToken(tokenString string) (*jwt.Token, error) {
	token, parseErr := jwt.Parse(tokenString, func(t *jwt.Token) (interface{}, error) {
		_, ok := t.Method.(*jwt.SigningMethodHMAC)
		if !ok {
			fmt.Println("bad signed method received")
			return nil, fmt.Errorf("잘못된 요청입니다")
		}

		env, _ := LoadEnv()
		jwtSecret := env.Token.Secret

		return []byte(jwtSecret), nil
	})

	return token, parseErr
}

func isExpired(expired string) bool {
	generatedTime, _ := time.Parse(time.RFC3339, expired)
	elapsed := time.Until(generatedTime)

	return elapsed.Minutes() < 0
}

func getToken(c *gin.Context) (string, error) {
	var header string
	if c.Request.Header.Get("Authorization") != "" {
		header = c.Request.Header.Get("Authorization")
	} else {
		fmt.Println("unauthorized request")
		return "", fmt.Errorf("권한이 없습니다")
	}
	tokenString := ExtractToken(header)

	return tokenString, nil
}

func checkTokenSecret(tokenString string) error {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		env, _ := LoadEnv()
		secret := env.Token.Secret

		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			fmt.Printf("unexpected signing method: %v\n", token.Header["alg"])
			return nil, fmt.Errorf("잘못된 요청입니다")
		}
		return []byte(secret), nil
	})

	if err != nil {
		return err
	}
	_, ok := token.Claims.(jwt.MapClaims)
	if ok && token.Valid {
		return nil
	}

	fmt.Println("invalid token")
	return fmt.Errorf("잘못된 요청입니다")
}

// =================================================================

func ExtractToken(header string) string {
	// description: Authorization Token의 형식은 `Bearer ${token}`의 형식이어야 합니다.
	headerSplit := strings.Split(header, " ")

	if len(headerSplit) != 2 {
		return ""
	}

	return headerSplit[1]
}

func GenerateToken(payload map[string]interface{}) string {
	token := generateToken(payload)
	tokenString := encryptToken(token)

	return tokenString
}

func ValidateToken(c *gin.Context) (map[string]interface{}, error) {
	tokenString, err := getToken(c)
	if err != nil {
		return nil, err
	}

	err = checkTokenSecret(tokenString)
	if err != nil {
		return nil, err
	}

	payload, err := decryptToken(tokenString)
	if err != nil {
		return nil, err
	}

	// description: Check Token Is Expired
	expired, exist := payload["expired"].(string)
	if !exist {
		fmt.Println("failed to get expiration time")
		return nil, fmt.Errorf("잘못된 요청입니다")
	}
	// todo: Add Expiration Check Function
	if isExpired(expired) {
		fmt.Println("token is expired")
		return nil, fmt.Errorf("토큰이 만료됐습니다")
	}

	return payload, nil
}
