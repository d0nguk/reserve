package repositories

import (
	"reserve_backend/common/constants"
	"reserve_backend/common/structs/dto"
	"reserve_backend/common/structs/schemas"
	"reserve_backend/common/utils"
)

// type RoomRepository interface {
// 	FindRooms(showAllRooms bool) ([]schemas.RoomSchema, error)
// 	InsertRoom(room schemas.RoomSchema) error
// 	UpdateRoom(body dto.EditRoomRequest) error
// 	DeleteRoom(id string) error
// }

type RoomRepository struct{}

var roomRepositoryInstance *RoomRepository = nil

func RoomRepositoryInstance() *RoomRepository {
	if roomRepositoryInstance == nil {
		roomRepositoryInstance = &RoomRepository{}
	}

	return roomRepositoryInstance
}

func (r *RoomRepository) FindRooms(showAllRooms bool) ([]schemas.RoomSchema, error) {
	filter := map[string]interface{}{}
	if !showAllRooms {
		filter["isActive"] = true
	}

	return utils.Find[schemas.RoomSchema](constants.COLLECTION_ROOM, filter)
}

func (r *RoomRepository) InsertRoom(room schemas.RoomSchema) error {
	return utils.InsertOne(constants.COLLECTION_ROOM, room)
}

func (r *RoomRepository) UpdateRoom(body dto.EditRoomRequest) error {
	filter := map[string]interface{}{
		"id": body.Id,
	}
	update := map[string]interface{}{
		"$set": map[string]interface{}{
			"name":     body.Name,
			"isActive": body.IsActive,
			"open":     body.Open,
			"close":    body.Close,
			"image":    body.Image,
		},
	}

	return utils.UpdateOne(constants.COLLECTION_ROOM, filter, update)
}

func (r *RoomRepository) DeleteRoom(id string) error {
	filter := map[string]interface{}{
		"id": id,
	}

	return utils.DeleteOne(constants.COLLECTION_ROOM, filter)
}
