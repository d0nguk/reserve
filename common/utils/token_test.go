package utils

import (
	"fmt"
	"testing"
)

func testGenerateToken(t *testing.T) {
	res := GenerateToken(map[string]interface{}{
		"id":         "admin",
		"name":       "김동욱",
		"permission": "admin",
	})

	fmt.Println(res)
}

func TestGenerateToken(t *testing.T) {
	t.Run("generate token", testGenerateToken)
}
