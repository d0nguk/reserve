package constants

const API string = "/apis/v1"

const (
	API_AUTH             string = "/auth"
	API_AUTH_LOGIN       string = "/login"
	API_AUTH_LOGIN_TOKEN string = "/login/token"
	API_AUTH_LOGIN_ADMIN string = "/login/admin"

	API_RESERVE                                  string = "/reserve"
	API_RESERVE_GET_RESERVE_LIST                 string = "/list"
	API_RESERVE_GET_RESERVE_LIST_USING_ACCOUNT   string = "/list/account"
	API_RESERVE_GET_RESERVE_LIST_USING_ROOM      string = "/list/room"
	API_RESERVE_GET_RESERVE_LIST_USING_ROOM_DATE string = "/list/room_date"
	API_RESERVE_GET_CANCELABLE_RESERVE_LIST      string = "/list/cancelable"
	API_RESERVE_CREATE_RESERVE                   string = "/create"
	API_RESERVE_DELETE_RESERVE                   string = "/delete"

	API_ACCOUNT                               string = "/account"
	API_ACCOUNT_GET_ACCOUNT_LIST              string = "/list"
	API_ACCOUNT_GET_ACCOUNT_DETAIL            string = "/detail"
	API_ACCOUNT_CREATE_ACCOUNT                string = "/create"
	API_ACCOUNT_EDIT_ACCOUNT                  string = "/edit"
	API_ACCOUNT_DELETE_ACCOUNT                string = "/delete"
	API_ACCOUNT_RESET_WARNING_IN_ALL_ACCOUNTS string = "/warning/reset"

	API_ROOM               string = "/room"
	API_ROOM_GET_ROOM_LIST string = "/list"
	API_ROOM_INSERT_ROOM   string = "/create"
	API_ROOM_EDIT_ROOM     string = "/edit"
	API_ROOM_DELETE_ROOM   string = "/delete"
)
