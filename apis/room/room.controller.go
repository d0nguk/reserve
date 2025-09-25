package room

import (
	"fmt"
	"net/http"
	"reserve_backend/common/structs/dto"
	"reserve_backend/common/utils"

	"github.com/gin-gonic/gin"
)

type RoomController interface {
	GetRoomList() gin.HandlerFunc
	CreateRoom() gin.HandlerFunc
	EditRoom() gin.HandlerFunc
	DeleteRoom() gin.HandlerFunc
}

type RoomControllerImpl struct {
	roomService RoomService
}

var roomControllerInstance RoomController = nil

func RoomControllerInstance() RoomController {
	if roomControllerInstance == nil {
		roomControllerInstance = &RoomControllerImpl{
			roomService: RoomServiceInstance(),
		}
	}

	return roomControllerInstance
}

func (con *RoomControllerImpl) GetRoomList() gin.HandlerFunc {
	return func(c *gin.Context) {
		var body dto.GetRoomListRequest
		if err := c.BindJSON(&body); err != nil {
			fmt.Println("[GetRoomList] Error Occured")
			fmt.Printf("  - Error : %s\n", err.Error())
			utils.FailureResponse(c, http.StatusBadRequest, "잘못된 요청입니다.", nil)
			return
		}

		res, err := con.roomService.GetRoomList(body.ShowAllRooms)
		if err != nil {
			utils.FailureResponse(c, http.StatusServiceUnavailable, err.Error(), nil)
			return
		}

		utils.SuccessResponse(c, http.StatusOK, "success", res)
	}
}

func (con *RoomControllerImpl) CreateRoom() gin.HandlerFunc {
	return func(c *gin.Context) {
		var body dto.CreateRoomRequest

		if err := c.BindJSON(&body); err != nil {
			fmt.Println("[CreateRoom] Error Occured")
			fmt.Printf("  - Error : %s\n", err.Error())
			utils.FailureResponse(c, http.StatusBadRequest, "잘못된 요청입니다.", nil)
			return
		}

		err := con.roomService.CreateRoom(body)
		if err != nil {
			utils.FailureResponse(c, http.StatusServiceUnavailable, err.Error(), nil)
			return
		}

		utils.SuccessResponse(c, http.StatusOK, "success", nil)
	}
}

func (con *RoomControllerImpl) EditRoom() gin.HandlerFunc {
	return func(c *gin.Context) {
		var body dto.EditRoomRequest

		if err := c.BindJSON(&body); err != nil {
			fmt.Println("[EditRoom] Error Occured")
			fmt.Printf("  - Error : %s\n", err.Error())
			utils.FailureResponse(c, http.StatusBadRequest, "잘못된 요청입니다.", nil)
			return
		}

		err := con.roomService.EditRoom(body)
		if err != nil {
			utils.FailureResponse(c, http.StatusServiceUnavailable, err.Error(), nil)
			return
		}

		utils.SuccessResponse(c, http.StatusOK, "success", nil)
	}
}

func (con *RoomControllerImpl) DeleteRoom() gin.HandlerFunc {
	return func(c *gin.Context) {
		var body dto.DeleteRoomRequest

		if err := c.BindJSON(&body); err != nil {
			fmt.Println("[DeleteRoom] Error Occured")
			fmt.Printf("  - Error : %s\n", err.Error())
			utils.FailureResponse(c, http.StatusBadRequest, "잘못된 요청입니다.", nil)
			return
		}

		err := con.roomService.DeleteRoom(body.Id)
		if err != nil {
			utils.FailureResponse(c, http.StatusServiceUnavailable, err.Error(), nil)
			return
		}

		utils.SuccessResponse(c, http.StatusOK, "success", nil)
	}
}
