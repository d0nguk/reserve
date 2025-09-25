package dto

type GetReservationListByAccountRequest struct {
	UserId string `json:"userId"`
}

type GetReservationListUsingRoomRequest struct {
	RoomId string `json:"roomId"`
}
type GetReservationListByRoomAndDateRequest struct {
	RoomId string `json:"roomId"`
	Date   string `json:"date"`
}

type ReserveRequest struct {
	UserId      string   `json:"userId"`
	RoomId      string   `json:"roomId"`
	ReserveDate string   `json:"reserveDate"`
	ReserveTime []string `json:"reserveTime"`
}

type CancelReserveRequest struct {
	UserId      string `json:"userId"`
	RoomId      string `json:"roomId"`
	ReserveDate string `json:"reserveDate"`
	ReserveTime string `json:"reserveTime"`
}

type GetReservationListByRoomAndDateResponse struct {
	Date        string `json:"date"`
	UserId      string `json:"userId"`
	UserName    string `json:"userName"`
	RoomId      string `json:"roomId"`
	RoomName    string `json:"roomName"`
	ReserveDate string `json:"reserveDate"`
	ReserveTime string `json:"reserveTime"`
}

/*
  final String date;
  final String userId;
  final String userName;
  final String roomId;
  final String roomName;
  final String reserveDate;
  final String reserveTime;
*/
