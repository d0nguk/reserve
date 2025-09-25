package utils

import (
	"context"
	"fmt"
	"reserve_backend/common/structs/schemas"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var dbClient *mongo.Client
var dbName string

func ConnectDatabase(host string, name string, option string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	clientOptions := options.Client().ApplyURI(host + name + option)

	for i := 1; i <= 10; i++ {
		client, err := mongo.Connect(ctx, clientOptions)
		if err == nil {
			dbClient = client
			dbName = name
			return nil
		}

		fmt.Printf("failed to connecting mongodb (%d / 10)\n", i)
	}

	return nil
}

func DisconnectDatabase() {
	err := dbClient.Disconnect(context.TODO())
	if err != nil {
		fmt.Println(err.Error())
	}
	dbClient = nil
}

// func GetDatabaseClient() *mongo.Client {
// 	return dbClient;
// }

func getCollection(collectionName string) *mongo.Collection {
	return dbClient.Database(dbName).Collection(collectionName)
}

func InsertOne[T schemas.ALL_SCHEMA](collectionName string, document T) error {
	collection := getCollection(collectionName)
	_, err := collection.InsertOne(context.TODO(), document)
	if err != nil {
		fmt.Println(err)
		return err
	}

	return nil
}

func InsertMany[T schemas.ALL_SCHEMA](collectionName string, documents []T) error {
	interfaces := make([]interface{}, len(documents))
	for i, v := range documents {
		interfaces[i] = v
	}

	collection := getCollection(collectionName)
	_, err := collection.InsertMany(context.TODO(), interfaces)
	if err != nil {
		fmt.Println(err)
		return err
	}

	return nil
}

// todo: Projection, Sort 추가
func Find[T schemas.ALL_SCHEMA](collectionName string, filter map[string]interface{}) ([]T, error) {
	var results []T

	collection := getCollection(collectionName)
	cursor, err := collection.Find(context.Background(), filter)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, err
	}
	defer cursor.Close(context.Background())

	for cursor.Next(context.Background()) {
		var doc T
		if err := cursor.Decode(&doc); err != nil {
			return nil, err
		}
		results = append(results, doc)
	}

	if err := cursor.Err(); err != nil {
		return nil, err
	}

	return results, nil
}

func FindOne[T schemas.ALL_SCHEMA](collectionName string, filter map[string]interface{}) (T, error) {
	var result T

	if filter == nil {
		return result, fmt.Errorf("find filter must be provided")
	}

	collection := getCollection(collectionName)
	findResult := collection.FindOne(context.Background(), filter)
	findErr := findResult.Err()

	if findErr != nil {
		return result, findErr
	}

	decodeErr := findResult.Decode(&result)
	if decodeErr != nil {
		return result, decodeErr
	}

	return result, nil
}

func FindLatestOne[T schemas.ALL_SCHEMA](collectionName string, filter map[string]interface{}) (T, error) {
	var result T

	if filter == nil {
		return result, fmt.Errorf("find filter must be provided")
	}

	sort := map[string]interface{}{
		"_id": -1,
	}

	collection := getCollection(collectionName)
	opts := options.FindOne().SetSort(sort)
	findResult := collection.FindOne(context.Background(), filter, opts)
	findErr := findResult.Err()

	if findErr != nil {
		return result, findErr
	}

	decodeErr := findResult.Decode(&result)
	if decodeErr != nil {
		return result, decodeErr
	}

	return result, nil
}

func GetDocumentCount(collectionName string, filter map[string]interface{}) (int64, error) {
	collection := getCollection(collectionName)
	return collection.CountDocuments(context.TODO(), filter)
}

func UpdateOne(collectionName string, filter map[string]interface{}, update map[string]interface{}) error {
	collection := getCollection(collectionName)

	if filter == nil {
		return fmt.Errorf("find filter must be provided")
	}

	_, err := collection.UpdateOne(
		context.Background(),
		filter,
		update,
	)

	return err
}

func UpdateMany(collectionName string, filter map[string]interface{}, update map[string]interface{}) error {
	collection := getCollection(collectionName)

	_, err := collection.UpdateMany(
		context.Background(),
		filter,
		update,
	)

	return err
}

func DeleteOne(collectionName string, filter map[string]interface{}) error {
	if filter == nil {
		return fmt.Errorf("find filter must be provided")
	}

	collection := getCollection(collectionName)
	_, deleteErr := collection.DeleteOne(context.Background(), filter)

	return deleteErr
}

func DeleteMany(collectionName string, filter map[string]interface{}) error {
	if filter == nil {
		return fmt.Errorf("find filter must be provided")
	}

	collection := getCollection(collectionName)
	_, deleteErr := collection.DeleteMany(context.Background(), filter)

	return deleteErr
}

func Aggregate(collectionName string, pipeline mongo.Pipeline) ([]map[string]interface{}, error) {
	collection := getCollection(collectionName)
	cursor, err := collection.Aggregate(context.Background(), pipeline)
	if err != nil {
		return nil, err
	}
	results := []map[string]interface{}{}
	err = cursor.All(context.Background(), &results)

	if err != nil {
		return nil, err
	}

	return results, nil
}
