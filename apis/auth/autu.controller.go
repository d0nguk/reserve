package auth

import (
	"fmt"
	"net/http"
	"reserve_backend/common/structs/dto"
	"reserve_backend/common/utils"

	"github.com/gin-gonic/gin"
)

type AuthController interface {
	Login() gin.HandlerFunc
	LoginToken() gin.HandlerFunc
	LoginAdmin() gin.HandlerFunc
}

type AuthControllerImpl struct {
	authService AuthService
}

var authControllerInstance AuthController = nil

func AuthControllerInstance() AuthController {
	if authControllerInstance == nil {
		authControllerInstance = &AuthControllerImpl{
			authService: AuthServiceInstance(),
		}
	}

	return authControllerInstance
}

func (con *AuthControllerImpl) Login() gin.HandlerFunc {
	return func(c *gin.Context) {
		var body dto.LoginRequest
		if err := c.BindJSON(&body); err != nil {
			fmt.Println("[Login] Error Occured")
			fmt.Printf("  - Error : %s\n", err.Error())
			utils.FailureResponse(c, http.StatusBadRequest, "잘못된 요청입니다.", nil)
			return
		}

		res, err := con.authService.Login(body.Id, body.Password)
		if err != nil {
			if err.Error() == "unauthorized" {
				utils.FailureResponse(c, http.StatusUnauthorized, err.Error(), nil)
			} else {
				utils.FailureResponse(c, http.StatusServiceUnavailable, err.Error(), nil)
			}
			return
		}

		utils.SuccessResponse(c, http.StatusOK, "success", res)
	}
}

func (con *AuthControllerImpl) LoginToken() gin.HandlerFunc {
	return func(c *gin.Context) {
		var body dto.LoginTokenRequest
		if err := c.BindJSON(&body); err != nil {
			fmt.Println("[LoginAdmin] Error Occured")
			fmt.Printf("  - Error : %s\n", err.Error())
			utils.FailureResponse(c, http.StatusBadRequest, "잘못된 요청입니다.", nil)
			return
		}

		_, err := utils.ValidateToken(c)
		if err != nil {
			utils.FailureResponse(c, http.StatusUnauthorized, err.Error(), nil)
			return
		}

		res, err := con.authService.GenerateToken(body.Id)
		if err != nil {
			utils.FailureResponse(c, http.StatusServiceUnavailable, err.Error(), nil)
			return
		}

		utils.SuccessResponse(c, http.StatusOK, "success", res)
	}
}

func (con *AuthControllerImpl) LoginAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		var body dto.LoginRequest
		if err := c.BindJSON(&body); err != nil {
			fmt.Println("[LoginAdmin] Error Occured")
			fmt.Printf("  - Error : %s\n", err.Error())
			utils.FailureResponse(c, http.StatusBadRequest, "잘못된 요청입니다.", nil)
			return
		}
	}
}
