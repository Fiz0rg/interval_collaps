package fixture

import (
	"context"
	"math/rand"
	"sync"
	fileworker "time_app/infra/file_worker"
	"time_app/infra/logger"
	"time_app/internal/domain/model"
	"time_app/internal/infrastructure/db"

	"go.mongodb.org/mongo-driver/bson"
	"go.uber.org/zap"
)

func CreateOneCategory(
	resource *db.Resource,
	ctx context.Context,
	user *model.User,
	category *model.Category,
) model.Category {
	if user == nil {
		logger.LoggerInstance.Error("User not provided")
	}

	if category == nil {
		pos := int(1)
		active := true
		obj := defaultCategory(*user, &pos, &active)
		category = &obj
	}

	c := resource.DB.Collection("Category")
	stmt, err := c.InsertOne(ctx, category)
	if err != nil {
		logger.LoggerInstance.Error("Insert Category error",
			zap.Error(err),
		)
	}

	filter := bson.M{"_id": stmt.InsertedID}
	created_obj := c.FindOne(ctx, filter)

	var res model.Category
	err = created_obj.Decode(&res)
	if err != nil {
		logger.LoggerInstance.Error("Decode error",
			zap.Error(err),
		)
	}
	return res
}

func defaultCategory(user model.User, pos *int, active *bool) model.Category {

	if active == nil {
		active = func() *bool {
			b := rand.Intn(2) == 0
			return &b
		}()
	}
	if pos == nil {
		pos = new(int)
		*pos = rand.Intn(1000)
	}

	obj := model.Category{
		UUID:     GenUUID(),
		UserUUID: user.UUID,
		NAME:     genName(),
		ICON:     genString(),
		COLOR:    genString(),
		POSITION: pos,
		ACTIVE:   *active,
	}
	return obj
}

func CreateArrangeCategoryList(context context.Context, db *db.Resource, userList []model.User, lenList int) []model.Category {
	categoryList := make([]model.Category, 0, lenList)
	for i := 0; i < lenList; i++ {
		pos := 1
		for _, user := range userList {
			active := true
			category := defaultCategory(user, &pos, &active)
			pos += 1
			categoryList = append(categoryList, category)
		}
	}

	collection := db.DB.Collection("Category")
	batchSize := 50_000
	loadDataToDatabase(context, categoryList, collection, batchSize)

	return categoryList
}

func CreateCategoriesFromJsonFile(db *db.Resource, ctx context.Context, insertChannel chan InsertJob) []model.Category {
	collection := db.DB.Collection("Category")
	filename := "timeappdb.Category500_20_280_v2.json"

	fw := fileworker.FileWorkerImpl[model.Category]{}

	filepath, _ := fw.GetFilePath(filename)

	res := make([]model.Category, 0, 10_000)

	readChan := make(chan []model.Category, 5)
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
