package fixture

import (
	"context"
<<<<<<< HEAD
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time_app/infra/logger"
	"time_app/internal/domain/model"
	"time_app/internal/infrastructure/db"

	"go.uber.org/zap"
=======
	"sync"
	fileworker "time_app/infra/file_worker"
	"time_app/internal/domain/model"
	"time_app/internal/infrastructure/db"
>>>>>>> easyjson_test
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

	fw := fileworker.FileWorkerImpl[model.User]{}
	filepath, _ := fw.GetFilePath(filename)

	res := make([]model.User, 0, 1000)
	readChan := make(chan []model.User, 5)

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for batch := range readChan {
			insertChannel <- InsertJob{Collection: collection, Items: toInterfaces(batch)}
		}
	}()

	fw.Read(readChan, filepath)
	close(readChan)
	wg.Wait()
	return res
}
