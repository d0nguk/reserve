package schemas

type ReserveSchema struct {
	Date        string `json:"date" bson:"date"`
	UserId      string `json:"userId" bson:"userId"`
	UserName    string `json:"userName,omitempty" bson:"userName,omitempty"`
	RoomId      string `json:"roomId" bson:"roomId"`
	RoomName    string `json:"roomName,omitempty" bson:"roomName,omitempty"`
	ReserveDate string `json:"reserveDate" bson:"reserveDate"`
	ReserveTime string `json:"reserveTime" bson:"reserveTime"`
}
