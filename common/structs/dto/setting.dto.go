package dto

type GetRoomListRequest struct {
	ShowAllRooms bool `json:"showAllRooms"`
}

type CreateRoomRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	IsActive    bool   `json:"isActive"`
	Open        int64  `json:"open"`
	Close       int64  `json:"close"`
	Image       string `json:"image"`
}

type EditRoomRequest struct {
	Id       string `json:"id"`
	Name     string `json:"name"`
	IsActive bool   `json:"isActive"`
	Open     int64  `json:"open"`
	Close    int64  `json:"close"`
	Image    string `json:"image"`
}

type DeleteRoomRequest struct {
	Id string `json:"id"`
}
