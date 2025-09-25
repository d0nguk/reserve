package reserve

import (
	"fmt"
	"net/http"
	"reserve_backend/common/structs/dto"
	"reserve_backend/common/utils"

	"github.com/gin-gonic/gin"
)

type ReserveController struct {
	reserveService *ReserveService
}

var reserveControllerInstance *ReserveController = nil

func ReserveControllerInstance() *ReserveController {
	if reserveControllerInstance == nil {
		reserveControllerInstance = &ReserveController{
			reserveService: ReserveServiceInstance(),
		}
	}

	return reserveControllerInstance
}

func (con *ReserveController) GetReserveList() gin.HandlerFunc {
	return func(c *gin.Context) {
		var body dto.GetReservationListByAccountRequest

		if err := c.BindJSON(&body); err != nil {
			fmt.Println("[GetReserveList] Error Occured")
			fmt.Printf("  - Error : %s\n", err.Error())
			utils.FailureResponse(c, http.StatusBadRequest, "잘못된 요청입니다.", nil)
			return
		}

		res, err := con.reserveService.GetReserveList()
		if err != nil {
			utils.FailureResponse(c, http.StatusServiceUnavailable, err.Error(), nil)
			return
		}

		utils.SuccessResponse(c, http.StatusOK, "success", res)
	}
}

func (con *ReserveController) GetReserveListByAccount() gin.HandlerFunc {
	return func(c *gin.Context) {
		var body dto.GetReservationListByAccountRequest

		if err := c.BindJSON(&body); err != nil {
			fmt.Println("[GetReserveListByAccount] Error Occured")
			fmt.Printf("  - Error : %s\n", err.Error())
			utils.FailureResponse(c, http.StatusBadRequest, "잘못된 요청입니다.", nil)
			return
		}

		res, err := con.reserveService.GetReserveListByAccount(body.UserId)
		if err != nil {
			utils.FailureResponse(c, http.StatusServiceUnavailable, err.Error(), nil)
			return
		}

		utils.SuccessResponse(c, http.StatusOK, "success", res)
	}
}

func (con *ReserveController) GetReserveListByRoom() gin.HandlerFunc {
	return func(c *gin.Context) {
		var body dto.GetReservationListUsingRoomRequest

		if err := c.BindJSON(&body); err != nil {
			fmt.Println("[GetReserveListByRoom] Error Occured")
			fmt.Printf("  - Error : %s\n", err.Error())
			utils.FailureResponse(c, http.StatusBadRequest, "잘못된 요청입니다.", nil)
			return
		}

		res, err := con.reserveService.GetReserveListByRoom(body.RoomId)
		if err != nil {
			utils.FailureResponse(c, http.StatusServiceUnavailable, err.Error(), nil)
			return
		}

		utils.SuccessResponse(c, http.StatusOK, "success", res)
	}
}

func (con *ReserveController) GetReserveListByRoomAndDate() gin.HandlerFunc {
	return func(c *gin.Context) {
		var body dto.GetReservationListByRoomAndDateRequest

		if err := c.BindJSON(&body); err != nil {
			fmt.Println("[GetReserveListByRoomAndDate] Error Occured")
			fmt.Printf("  - Error : %s\n", err.Error())
			utils.FailureResponse(c, http.StatusBadRequest, "잘못된 요청입니다.", nil)
			return
		}

		res, err := con.reserveService.GetReserveListByRoomAndDate(body.RoomId, body.Date)
		if err != nil {
			utils.FailureResponse(c, http.StatusServiceUnavailable, err.Error(), nil)
			return
		}

		utils.SuccessResponse(c, http.StatusOK, "success", res)
	}
}

func (con *ReserveController) Reserve() gin.HandlerFunc {
	return func(c *gin.Context) {
		var body dto.ReserveRequest

		if err := c.BindJSON(&body); err != nil {
			fmt.Println("[Reserve] Error Occured")
			fmt.Printf("  - Error : %s\n", err.Error())
			utils.FailureResponse(c, http.StatusBadRequest, "잘못된 요청입니다.", nil)
			return
		}

		err := con.reserveService.Reserve(body)
		if err != nil {
			utils.FailureResponse(c, http.StatusServiceUnavailable, err.Error(), nil)
			return
		}

		utils.SuccessResponse(c, http.StatusOK, "success", nil)
	}
}

func (con *ReserveController) CancelReserve() gin.HandlerFunc {
	return func(c *gin.Context) {
		var body dto.CancelReserveRequest

		if err := c.BindJSON(&body); err != nil {
			fmt.Println("[CancelReserve] Error Occured")
			fmt.Printf("  - Error : %s\n", err.Error())
			utils.FailureResponse(c, http.StatusBadRequest, "잘못된 요청입니다.", nil)
			return
		}

		id := c.GetString("id")

		err := con.reserveService.CancelReserve(body, id)
		if err != nil {
			utils.FailureResponse(c, http.StatusServiceUnavailable, err.Error(), nil)
			return
		}

		utils.SuccessResponse(c, http.StatusOK, "success", nil)
	}
}

func (con *ReserveController) GetCancelableReserveList() gin.HandlerFunc {
	return func(c *gin.Context) {
		res, err := con.reserveService.GetCancelableReserveList()
		if err != nil {
			utils.FailureResponse(c, http.StatusServiceUnavailable, err.Error(), nil)
			return
		}

		utils.SuccessResponse(c, http.StatusOK, "success", res)
	}
}
