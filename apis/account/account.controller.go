package account

import (
	"fmt"
	"net/http"
	"reserve_backend/common/structs/dto"
	"reserve_backend/common/utils"

	"github.com/gin-gonic/gin"
)

type AccountController struct {
	accountService *AccountService
}

var accountControllerInstance *AccountController = nil

func AccountControllerInstance() *AccountController {
	if accountControllerInstance == nil {
		accountControllerInstance = &AccountController{
			accountService: AccountServiceInstance(),
		}
	}

	return accountControllerInstance
}

func (con *AccountController) GetAccountList() gin.HandlerFunc {
	return func(c *gin.Context) {
		res, err := con.accountService.GetAccountList()
		if err != nil {
			utils.FailureResponse(c, http.StatusServiceUnavailable, err.Error(), nil)
			return
		}

		utils.SuccessResponse(c, http.StatusOK, "success", res)
	}
}

func (con *AccountController) GetAccountDetail() gin.HandlerFunc {
	return func(c *gin.Context) {
		var body dto.GetAccountDetailRequest

		if err := c.BindJSON(&body); err != nil {
			fmt.Println("[GetAccountDetail] Error Occured")
			fmt.Printf("  - Error : %s\n", err.Error())
			utils.FailureResponse(c, http.StatusBadRequest, "잘못된 요청입니다.", nil)
			return
		}

		res, err := con.accountService.GetAccountDetail(body.Id)
		if err != nil {
			utils.FailureResponse(c, http.StatusServiceUnavailable, err.Error(), nil)
			return
		}

		utils.SuccessResponse(c, http.StatusOK, "success", res)
	}
}

func (con *AccountController) CreateAccount() gin.HandlerFunc {
	return func(c *gin.Context) {
		var body dto.CreateAccountRequest

		if err := c.BindJSON(&body); err != nil {
			fmt.Println("[CreateAccount] Error Occured")
			fmt.Printf("  - Error : %s\n", err.Error())
			utils.FailureResponse(c, http.StatusBadRequest, "잘못된 요청입니다.", nil)
			return
		}

		err := con.accountService.CreateAccount(body.Id, body.Password, body.Name, body.Permission)
		if err != nil {
			utils.FailureResponse(c, http.StatusServiceUnavailable, err.Error(), nil)
			return
		}

		utils.SuccessResponse(c, http.StatusOK, "success", nil)
	}
}

func (con *AccountController) EditAccount() gin.HandlerFunc {
	return func(c *gin.Context) {
		var body dto.EditAccountRequest

		if err := c.BindJSON(&body); err != nil {
			fmt.Println("[EditAccount] Error Occured")
			fmt.Printf("  - Error : %s\n", err.Error())
			utils.FailureResponse(c, http.StatusBadRequest, "잘못된 요청입니다.", nil)
			return
		}

		err := con.accountService.EditAccount(body)
		if err != nil {
			utils.FailureResponse(c, http.StatusServiceUnavailable, err.Error(), nil)
			return
		}

		utils.SuccessResponse(c, http.StatusOK, "success", nil)
	}
}

func (con *AccountController) DeleteAccount() gin.HandlerFunc {
	return func(c *gin.Context) {
		var body dto.DeleteAccountRequest

		if err := c.BindJSON(&body); err != nil {
			fmt.Println("[DeleteAccount] Error Occured")
			fmt.Printf("  - Error : %s\n", err.Error())
			utils.FailureResponse(c, http.StatusBadRequest, "잘못된 요청입니다.", nil)
			return
		}

		err := con.accountService.DeleteAccount(body.Id)
		if err != nil {
			utils.FailureResponse(c, http.StatusServiceUnavailable, err.Error(), nil)
			return
		}

		utils.SuccessResponse(c, http.StatusOK, "success", nil)
	}
}

func (con *AccountController) ResetWarningCount() gin.HandlerFunc {
	return func(c *gin.Context) {
		err := con.accountService.ResetWarningCount()
		if err != nil {
			utils.FailureResponse(c, http.StatusServiceUnavailable, err.Error(), nil)
			return
		}

		utils.SuccessResponse(c, http.StatusOK, "success", nil)
	}
}
