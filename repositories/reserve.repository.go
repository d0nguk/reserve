package repositories

import (
	"fmt"
	"reserve_backend/common/constants"
	"reserve_backend/common/structs/dto"
	"reserve_backend/common/structs/schemas"
	"reserve_backend/common/utils"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

// type ReserveRepository interface {
// 	FindReserveList() ([]schemas.ReserveSchema, error)
// 	FindReserveListByAccount(id string) ([]schemas.ReserveSchema, error)
// 	FindReserveCountByAccountAndDate(id string, date string) (int64, error)
// 	FindReserveByAccountAndDate(userId string, reserveDate string, reserveTime string) (schemas.ReserveSchema, error)
// 	FindReserveListByRoom(id string) ([]schemas.ReserveSchema, error)
// 	FindReserveListByRoomAndDate(id string, date string) ([]schemas.ReserveSchema, error)
// 	InsertReserve(userId string, roomId string, reserveDate string, reserveTimes []string) error
// 	DeleteReserve(userId string, roomId string, reserveDate string, reserveTime string) error
// 	DeleteReserveInId(userId string) error

// 	FindCancelableReserveList() ([]schemas.ReserveSchema, error)
// }

type ReserveRepository struct{}

var reserveRepositoryInstance *ReserveRepository = nil

func ReserveRepositoryInstance() *ReserveRepository {
	if reserveRepositoryInstance == nil {
		reserveRepositoryInstance = &ReserveRepository{}
	}

	return reserveRepositoryInstance
}

func (r *ReserveRepository) FindReserveList() ([]schemas.ReserveSchema, error) {
	reserves, findErr := utils.Find[schemas.ReserveSchema](constants.COLLECTION_RESERVE, map[string]interface{}{})
	if findErr != nil {
		return nil, findErr
	}

	return reserves, nil
}

func (r *ReserveRepository) FindReserveListByAccount(id string) ([]schemas.ReserveSchema, error) {
	now := time.Now()
	currentDate := now.Format("2006-01-02")
	currentHour := now.Format("15")

	pipeline := mongo.Pipeline{
		bson.D{
			{Key: "$match", Value: bson.D{
				{Key: "userId", Value: id},
			}},
		},
		bson.D{
			{Key: "$lookup", Value: bson.D{
				{Key: "from", Value: constants.COLLECTION_ACCOUNT},
				{Key: "localField", Value: "userId"},
				{Key: "foreignField", Value: "id"},
				{Key: "as", Value: "user"},
			}},
		},
		bson.D{
			{Key: "$unwind", Value: "$user"},
		},
		bson.D{
			{Key: "$lookup", Value: bson.D{
				{Key: "from", Value: constants.COLLECTION_ROOM},
				{Key: "localField", Value: "roomId"},
				{Key: "foreignField", Value: "id"},
				{Key: "as", Value: "room"},
			}},
		},
		bson.D{
			{Key: "$unwind", Value: "$room"},
		},
		bson.D{
			{Key: "$addFields", Value: bson.D{
				{Key: "reserveDateOnly", Value: bson.D{
					{Key: "$substr", Value: bson.A{"$reserveDate", 0, 10}},
				}},
			}},
		},
		bson.D{
			{Key: "$match", Value: bson.D{
				{Key: "$or", Value: bson.A{
					bson.D{{Key: "reserveDateOnly", Value: bson.D{
						{Key: "$gt", Value: currentDate},
					}}},
					bson.D{{Key: "$and", Value: bson.A{
						bson.D{{Key: "reserveDateOnly", Value: bson.D{
							{Key: "$eq", Value: currentDate},
						}}},
						bson.D{{Key: "reserveTime", Value: bson.D{
							{Key: "$gte", Value: currentHour},
						}}},
					}}},
				}},
			}},
		},
		bson.D{
			{Key: "$project", Value: bson.D{
				{Key: "date", Value: 1},
				{Key: "userId", Value: 1},
				{Key: "roomId", Value: 1},
				{Key: "reserveDate", Value: 1},
				{Key: "reserveTime", Value: 1},
				{Key: "userName", Value: "$user.name"},
				{Key: "roomName", Value: "$room.name"},
			}},
		},
		bson.D{
			{Key: "$sort", Value: bson.D{
				{Key: "reserveDate", Value: 1},
				{Key: "reserveTime", Value: 1},
			}},
		},
	}

	res, err := utils.Aggregate(constants.COLLECTION_RESERVE, pipeline)
	if err != nil {
		return nil, err
	}

	reserves := []schemas.ReserveSchema{}
	for _, v := range res {
		reserves = append(reserves, schemas.ReserveSchema{
			Date:        v["date"].(string),
			UserId:      v["userId"].(string),
			UserName:    v["userName"].(string),
			RoomId:      v["roomId"].(string),
			RoomName:    v["roomName"].(string),
			ReserveDate: v["reserveDate"].(string),
			ReserveTime: v["reserveTime"].(string),
		})
	}

	return reserves, nil
}

func (r *ReserveRepository) FindReserveCountByAccountAndDate(id string, date string) (int64, error) {
	filter := map[string]interface{}{
		"userId":      id,
		"reserveDate": date,
	}

	return utils.GetDocumentCount(constants.COLLECTION_RESERVE, filter)
}

func (r *ReserveRepository) FindReserveByAccountAndDate(roomId string, userId string, reserveDate string, reserveTime string) (schemas.ReserveSchema, error) {
	filter := map[string]interface{}{
		"roomId":      roomId,
		"userId":      userId,
		"reserveDate": reserveDate,
		"reserveTime": reserveTime,
	}

	return utils.FindOne[schemas.ReserveSchema](constants.COLLECTION_RESERVE, filter)
}

func (r *ReserveRepository) FindReserveListByRoom(id string) ([]schemas.ReserveSchema, error) {
	filter := map[string]interface{}{
		"roomId": id,
	}

	reserves, findErr := utils.Find[schemas.ReserveSchema](constants.COLLECTION_RESERVE, filter)
	if findErr != nil {
		return nil, findErr
	}

	return reserves, nil
}

func (r *ReserveRepository) FindReserveListByRoomAndDate(id string, date string) ([]dto.GetReservationListByRoomAndDateResponse, error) {
	// filter := map[string]interface{}{
	// 	"roomId":      id,
	// 	"reserveDate": date,
	// }

	// reserves, findErr := utils.Find[schemas.ReserveSchema](constants.COLLECTION_RESERVE, filter)
	// if findErr != nil {
	// 	return nil, findErr
	// }

	// return reserves, nil

	pipeline := mongo.Pipeline{
		bson.D{
			{Key: "$match", Value: bson.D{
				{Key: "roomId", Value: id},
				{Key: "reserveDate", Value: date},
			}},
		},
		bson.D{
			{Key: "$lookup", Value: bson.D{
				{Key: "from", Value: constants.COLLECTION_ACCOUNT}, // accounts 컬렉션
				{Key: "localField", Value: "userId"},
				{Key: "foreignField", Value: "id"},
				{Key: "as", Value: "user"},
			}},
		},
		bson.D{
			{Key: "$unwind", Value: "$user"},
		},
		bson.D{
			{Key: "$lookup", Value: bson.D{
				{Key: "from", Value: constants.COLLECTION_ROOM}, // rooms 컬렉션
				{Key: "localField", Value: "roomId"},
				{Key: "foreignField", Value: "id"},
				{Key: "as", Value: "room"},
			}},
		},
		bson.D{
			{Key: "$unwind", Value: "$room"},
		},
		bson.D{
			{Key: "$addFields", Value: bson.D{
				{Key: "reserveTimeInt", Value: bson.D{
					{Key: "$toInt", Value: "$reserveTime"},
				}},
			}},
		},
		bson.D{
			{Key: "$project", Value: bson.D{
				{Key: "date", Value: 1},
				{Key: "userId", Value: 1},
				{Key: "roomId", Value: 1},
				{Key: "reserveDate", Value: 1},
				{Key: "reserveTime", Value: 1},
				{Key: "reserveTimeInt", Value: 1},
				{Key: "userName", Value: "$user.name"},
				{Key: "roomName", Value: "$room.name"},
			}},
		},
		bson.D{
			{Key: "$sort", Value: bson.D{
				{Key: "reserveDate", Value: 1},
				{Key: "reserveTimeInt", Value: 1},
			}},
		},
	}

	res, err := utils.Aggregate(constants.COLLECTION_RESERVE, pipeline)
	if err != nil {
		return nil, err
	}

	reserves := []dto.GetReservationListByRoomAndDateResponse{}
	for _, v := range res {
		reserves = append(reserves, dto.GetReservationListByRoomAndDateResponse{
			Date:        v["date"].(string),
			UserId:      v["userId"].(string),
			UserName:    v["userName"].(string),
			RoomId:      v["roomId"].(string),
			RoomName:    v["roomName"].(string),
			ReserveDate: v["reserveDate"].(string),
			ReserveTime: v["reserveTime"].(string),
		})
	}

	return reserves, nil
}

func (r *ReserveRepository) CheckAlreadyExist(roomId string, reserveDate string, reserveTimes []string) (bool, error) {
	filter := map[string]interface{}{
		"roomId":      roomId,
		"reserveDate": reserveDate,
		"reserveTime": map[string]interface{}{
			"$in": reserveTimes,
		},
	}

	count, err := utils.GetDocumentCount(constants.COLLECTION_RESERVE, filter)
	if err != nil {
		return false, err
	}

	return count > 0, nil
}

func (r *ReserveRepository) InsertReserve(userId string, roomId string, reserveDate string, reserveTimes []string) error {
	newReservations := []schemas.ReserveSchema{}
	date := time.Now().Format(time.RFC3339)

	count, err := utils.GetDocumentCount(constants.COLLECTION_RESERVE, map[string]interface{}{
		"roomId":      roomId,
		"reserveDate": reserveDate,
		"reserveTime": map[string]interface{}{
			"$in": reserveTimes,
		},
	})
	if err != nil {
		return err
	}
	if count > 0 {
		return fmt.Errorf(`해당 시각이 이미 예약되어 있습니다`)
	}

	for _, v := range reserveTimes {
		newReservations = append(newReservations, schemas.ReserveSchema{
			Date:        date,
			UserId:      userId,
			RoomId:      roomId,
			ReserveDate: reserveDate,
			ReserveTime: v,
		})
	}

	err = utils.InsertMany(constants.COLLECTION_RESERVE, newReservations)
	if err != nil {
		return err
	}

	return nil
}

func (r *ReserveRepository) DeleteReserve(userId string, roomId string, reserveDate string, reserveTime string) error {
	filter := map[string]interface{}{
		"userId":      userId,
		"roomId":      roomId,
		"reserveDate": reserveDate,
		"reserveTime": reserveTime,
	}

	deleteErr := utils.DeleteOne(constants.COLLECTION_RESERVE, filter)

	return deleteErr
}

func (r *ReserveRepository) DeleteReserveInId(userId string) error {
	filter := map[string]interface{}{
		"userId": userId,
	}

	deleteErr := utils.DeleteMany(constants.COLLECTION_RESERVE, filter)

	return deleteErr
}

func (r *ReserveRepository) FindCancelableReserveList() ([]schemas.ReserveSchema, error) {
	current := time.Now()

	timeOclock := time.Date(current.Year(), current.Month(), current.Day()-1, 0, 0, 0, 0, current.Location()).Format(time.RFC3339)
	// currentHour := fmt.Sprintf("02%d", current.Hour())

	pipeline := mongo.Pipeline{
		bson.D{
			{Key: "$match", Value: bson.D{
				{Key: "reserveDate", Value: bson.D{
					{Key: "$gte", Value: timeOclock},
				}},
			}},
		},
		bson.D{
			{Key: "$lookup", Value: bson.D{
				{Key: "from", Value: constants.COLLECTION_ACCOUNT}, // accounts 컬렉션
				{Key: "localField", Value: "userId"},
				{Key: "foreignField", Value: "id"},
				{Key: "as", Value: "user"},
			}},
		},
		bson.D{
			{Key: "$unwind", Value: "$user"},
		},
		bson.D{
			{Key: "$lookup", Value: bson.D{
				{Key: "from", Value: constants.COLLECTION_ROOM}, // rooms 컬렉션
				{Key: "localField", Value: "roomId"},
				{Key: "foreignField", Value: "id"},
				{Key: "as", Value: "room"},
			}},
		},
		bson.D{
			{Key: "$unwind", Value: "$room"},
		},
		bson.D{
			{Key: "$addFields", Value: bson.D{
				{Key: "reserveTimeInt", Value: bson.D{
					{Key: "$toInt", Value: "$reserveTime"},
				}},
			}},
		},
		bson.D{
			{Key: "$project", Value: bson.D{
				{Key: "date", Value: 1},
				{Key: "userId", Value: 1},
				{Key: "roomId", Value: 1},
				{Key: "reserveDate", Value: 1},
				{Key: "reserveTime", Value: 1},
				{Key: "reserveTimeInt", Value: 1},
				{Key: "userName", Value: "$user.name"},
				{Key: "roomName", Value: "$room.name"},
			}},
		},
		bson.D{
			{Key: "$sort", Value: bson.D{
				{Key: "reserveDate", Value: 1},
				{Key: "reserveTimeInt", Value: 1},
			}},
		},
	}

	res, err := utils.Aggregate(constants.COLLECTION_RESERVE, pipeline)
	if err != nil {
		return nil, err
	}

	reserves := []schemas.ReserveSchema{}
	for _, v := range res {
		reserves = append(reserves, schemas.ReserveSchema{
			Date:        v["date"].(string),
			UserId:      v["userId"].(string),
			UserName:    v["userName"].(string),
			RoomId:      v["roomId"].(string),
			RoomName:    v["roomName"].(string),
			ReserveDate: v["reserveDate"].(string),
			ReserveTime: v["reserveTime"].(string),
		})
	}

	return reserves, nil
}
