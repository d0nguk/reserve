package middlewares

import (
	"net/http"
	"reserve_backend/common/utils"

	"github.com/gin-gonic/gin"
)

func JwtAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		payload, err := utils.ValidateToken(c)
		if err != nil {
			utils.FailureResponse(c, http.StatusUnauthorized, "unauthorized", err)
			c.Abort()
			return
		}
		c.Set("id", payload["id"])
		c.Next()
	}
}
