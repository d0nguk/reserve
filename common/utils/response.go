package utils

import "github.com/gin-gonic/gin"

func ReturnResponse(c *gin.Context, statusCode int, data any, message string) {

}

func SuccessResponse(c *gin.Context, statusCode int, message string, data any) {
	c.JSON(statusCode, map[string]interface{}{
		"result":  true,
		"message": message,
		"data":    data,
	})
}

func FailureResponse(c *gin.Context, statusCode int, message string, data any) {
	c.JSON(statusCode, map[string]interface{}{
		"result":  false,
		"message": message,
		"data":    data,
	})
}
