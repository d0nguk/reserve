package router

import (
	"net/http"
	"reserve_backend/apis/account"
	"reserve_backend/apis/auth"
	"reserve_backend/apis/file"
	"reserve_backend/apis/reserve"
	"reserve_backend/apis/room"
	"reserve_backend/common/constants"
	"reserve_backend/middlewares"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

var routeDefault *gin.Engine
var route *gin.RouterGroup

func StartRouter() {
	routeDefault = gin.Default()

	// 파일 크기 제한 설정 (8MB)
	routeDefault.MaxMultipartMemory = 8 << 20

	// 업로드된 파일을 제공하기 위한 정적 파일 서버 설정
	routeDefault.Static("/uploads", "/app/uploads")

	config := cors.DefaultConfig()
	config.AllowAllOrigins = true
	config.AllowMethods = []string{"GET", "POST"}

	// routeDefault.Use(gin.Logger())
	routeDefault.Use(gin.Recovery())
	routeDefault.Use(cors.New(config))

	route = routeDefault.Group(constants.API)

	route.GET("/hello", func(c *gin.Context) {
		c.JSON(http.StatusOK, "Hello World!")
	})

	authHandler()

	route.Use(middlewares.JwtAuthMiddleware())

	accountHandler()
	roomHandler()
	reserveHandler()
	fileHandler()

	routeDefault.Run(":7199")
}

// description: AUTH Handler
func authHandler() {
	authRouteGroup := route.Group(constants.API_AUTH)
	authController := auth.AuthControllerInstance()

	authRouteGroup.POST(constants.API_AUTH_LOGIN, authController.Login())
	authRouteGroup.POST(constants.API_AUTH_LOGIN_TOKEN, authController.LoginToken())
	authRouteGroup.POST(constants.API_AUTH_LOGIN_ADMIN, authController.LoginAdmin())
}

// description: RESERVE Handler
func reserveHandler() {
	reserveRouteGroup := route.Group(constants.API_RESERVE)
	reserveController := reserve.ReserveControllerInstance()

	reserveRouteGroup.GET(constants.API_RESERVE_GET_RESERVE_LIST, reserveController.GetReserveList())
	reserveRouteGroup.GET(constants.API_RESERVE_GET_CANCELABLE_RESERVE_LIST, reserveController.GetCancelableReserveList())
	reserveRouteGroup.POST(constants.API_RESERVE_GET_RESERVE_LIST_USING_ACCOUNT, reserveController.GetReserveListByAccount())
	reserveRouteGroup.POST(constants.API_RESERVE_GET_RESERVE_LIST_USING_ROOM, reserveController.GetReserveListByRoom())
	reserveRouteGroup.POST(constants.API_RESERVE_GET_RESERVE_LIST_USING_ROOM_DATE, reserveController.GetReserveListByRoomAndDate())
	reserveRouteGroup.POST(constants.API_RESERVE_CREATE_RESERVE, reserveController.Reserve())
	reserveRouteGroup.POST(constants.API_RESERVE_DELETE_RESERVE, reserveController.CancelReserve())
}

// description: ACCOUNT Handler
func accountHandler() {
	accountRouteGroup := route.Group(constants.API_ACCOUNT)
	accountController := account.AccountControllerInstance()

	accountRouteGroup.GET(constants.API_ACCOUNT_GET_ACCOUNT_LIST, accountController.GetAccountList())
	accountRouteGroup.POST(constants.API_ACCOUNT_GET_ACCOUNT_DETAIL, accountController.GetAccountDetail())
	accountRouteGroup.POST(constants.API_ACCOUNT_CREATE_ACCOUNT, accountController.CreateAccount())
	accountRouteGroup.POST(constants.API_ACCOUNT_EDIT_ACCOUNT, accountController.EditAccount())
	accountRouteGroup.POST(constants.API_ACCOUNT_DELETE_ACCOUNT, accountController.DeleteAccount())
	accountRouteGroup.POST(constants.API_ACCOUNT_RESET_WARNING_IN_ALL_ACCOUNTS, accountController.ResetWarningCount())
}

// description: SETTING Handler
func roomHandler() {
	roomRouteGroup := route.Group(constants.API_ROOM)
	roomController := room.RoomControllerInstance()

	roomRouteGroup.POST(constants.API_ROOM_GET_ROOM_LIST, roomController.GetRoomList())
	roomRouteGroup.POST(constants.API_ROOM_INSERT_ROOM, roomController.CreateRoom())
	roomRouteGroup.POST(constants.API_ROOM_EDIT_ROOM, roomController.EditRoom())
	roomRouteGroup.POST(constants.API_ROOM_DELETE_ROOM, roomController.DeleteRoom())
}

// description: FILE Handler
func fileHandler() {
	fileRouterGroup := route.Group("file")
	fileController := file.FileControllerInstance()

	fileRouterGroup.POST("/upload", fileController.UploadImage())
	fileRouterGroup.GET("/download/:filename", fileController.DownloadImage())
}
