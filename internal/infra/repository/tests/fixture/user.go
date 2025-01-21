package fixture

import (
	"context"
	"encoding/json"
	"log"
	"os"
	"time_app/internal/domain/model"
	"time_app/internal/infra/db"
)

func CreateArrangeUserList(context context.Context, db *db.Resource, lenList int) []model.User {
	userList := make([]model.User, 0, lenList)
	for i := 0; i < lenList; i++ {
		user := model.User{
			UUID:  GenUUID(),
			NAME:  genName(),
			EMAIL: genString(),
		}
		userList = append(userList, user)
	}

	collection := db.DB.Collection("User")
	loadDataToDatabase(context, userList, collection, lenList)

	return userList
}

func CreateUsersFromJsonFile(db *db.Resource, ctx context.Context, insertChannel chan InsertJob) []model.User {
	collection := db.DB.Collection("User")
	filename := "timeappdb.User500_20_280_v2.json"

	fp := getFilePath(filename)
	file, err := os.Open(fp)
	if err != nil {
		log.Printf("(MAKE IT IN LOGGER) error opening file %s: %v", filename, err)
	}
	defer file.Close()

	decoder := json.NewDecoder(file)
	_, err = decoder.Token()

	if err != nil {
		panic("(MAKE IT IN LOGGER) Decoder Token User")
	}

	batchSize := 10_000
	res := make([]model.User, 0, batchSize)
	insertItems := make([]interface{}, 0, batchSize)

	for decoder.More() {
		var item model.User
		err = decoder.Decode(&item)
		if err != nil {
			log.Printf("(MAKE IT IN LOGGER) Decode file %v error", filename)
		}

		insertItems = append(insertItems, item)
		res = append(res, item)

		if len(insertItems) == batchSize {
			insertChannel <- InsertJob{Items: insertItems, Collection: collection}
			insertItems = insertItems[:0]
		}
	}
	if len(insertItems) > 0 {
		insertChannel <- InsertJob{Items: insertItems, Collection: collection}
	}
	_, _ = decoder.Token()
	return res
}
