package fixture

import (
	"context"
	"encoding/json"
	"log"
	"os"
	"time_app/app/repository/model"
	"time_app/db"

	"go.mongodb.org/mongo-driver/bson"
)

func CreateUser(
	resource *db.Resource,
	ctx context.Context,
) model.User {
	c := resource.DB.Collection("User")
	obj := model.User{
		UUID:  GenUUID(),
		NAME:  GenUUID(),
		EMAIL: "some@.com",
	}
	stmt, err := c.InsertOne(ctx, obj)
	if err != nil {
		log.Printf("Insert User ERROR, %v", err)
	}
	filter := bson.M{"_id": stmt.InsertedID}
	created_obj := c.FindOne(ctx, filter)

	var res model.User
	err = created_obj.Decode(&res)
	if err != nil {
		log.Printf("Decode User Error, %v", err)
	}
	return res
}

func CreateUsersFromJsonFile(db *db.Resource, ctx context.Context, insertChannel chan InsertJob) []model.User {
	collection := db.DB.Collection("User")
	filename := "timeappdb.User500_20_280_v2.json"

	fp := getFilePath(filename)
	file, err := os.Open(fp)
	if err != nil {
		log.Printf("error opening file %s: %v", filename, err)
	}
	defer file.Close()

	decoder := json.NewDecoder(file)
	_, err = decoder.Token()

	if err != nil {
		panic("Decoder Token User")
	}

	batchSize := 10_000
	res := make([]model.User, 0, 1600)
	insertItems := make([]interface{}, 0, batchSize)

	for decoder.More() {
		var item model.User
		err = decoder.Decode(&item)
		if err != nil {
			log.Printf("Decode file %v error", filename)
		}

		insertItems = append(insertItems, item)
		res = append(res, item)

		if len(insertItems) == batchSize {
			insertChannel <- InsertJob{Items: insertItems, Collection: collection}
			insertItems = []interface{}{}
		}
	}
	if len(insertItems) > 0 {
		insertChannel <- InsertJob{Items: insertItems, Collection: collection}
	}
	_, _ = decoder.Token()
	return res
}

// func CreateUserFromJSON(resource *db.Resource, chn chan InsertJob, fileData []interface{}) []model.User {
// 	collection := resource.DB.Collection("User")
// 	processFileData(fileData, collection, chn)

// 	res := make([]model.User, len(fileData))
// 	err := json.Unmarshal(fileData, &res)
// 	if err != nil {
// 		log.Printf("Err unmarshalling result, %v", err)
// 	}
// 	return res
// }
