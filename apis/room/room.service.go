package room

import (
	"reserve_backend/common/structs/dto"
	"reserve_backend/common/structs/schemas"
	"reserve_backend/common/utils"
	"reserve_backend/repositories"
)

type RoomService interface {
	GetRoomList(showAllRooms bool) ([]schemas.RoomSchema, error)
	CreateRoom(body dto.CreateRoomRequest) error
	EditRoom(body dto.EditRoomRequest) error
	DeleteRoom(id string) error
}

type RoomServiceImpl struct {
	roomRepository *repositories.RoomRepository
}

var roomServiceInstance RoomService = nil

func RoomServiceInstance() RoomService {
	if roomServiceInstance == nil {
		roomServiceInstance = &RoomServiceImpl{
			roomRepository: repositories.RoomRepositoryInstance(),
		}
	}

	return roomServiceInstance
}

func (s *RoomServiceImpl) GetRoomList(showAllRooms bool) ([]schemas.RoomSchema, error) {
	return s.roomRepository.FindRooms(showAllRooms)
}

func (s *RoomServiceImpl) CreateRoom(body dto.CreateRoomRequest) error {
	newRoom := schemas.RoomSchema{
		Id:          utils.GenerateRandomId(),
		Name:        body.Name,
		Description: body.Description,
		IsActive:    body.IsActive,
		Open:        body.Open,
		Close:       body.Close,
		Image:       body.Image,
	}

	return s.roomRepository.InsertRoom(newRoom)
}

func (s *RoomServiceImpl) EditRoom(body dto.EditRoomRequest) error {
	return s.roomRepository.UpdateRoom(body)
}

func (s *RoomServiceImpl) DeleteRoom(id string) error {
	return s.roomRepository.DeleteRoom(id)
}
