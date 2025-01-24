package fixture

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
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

	fp := getFilePath(filename)
	file, err := os.Open(fp)
	if err != nil {
		logger.LoggerInstance.Error("Open file error",
			zap.Error(err),
			zap.String("filename", fmt.Sprintf("%v", filename)),
		)
	}
	defer file.Close()

	decoder := json.NewDecoder(file)
	_, err = decoder.Token()
	if err != nil {
		logger.LoggerInstance.Error("Decode token '[' error",
			zap.Error(err),
		)
	}

	batchSize := 10_000
	res := make([]model.Category, 0, batchSize)
	insertItems := make([]interface{}, 0, batchSize)

	for decoder.More() {
		var item model.Category
		err = decoder.Decode(&item)
		if err != nil {
			logger.LoggerInstance.Error("Decode item error",
				zap.Error(err),
			)
		}

		insertItems = append(insertItems, item)
		res = append(res, item)

		if len(insertItems) == batchSize {
			insertChannel <- InsertJob{Collection: collection, Items: insertItems}
			insertItems = insertItems[:0]
		}
	}
	if len(insertItems) > 0 {
		insertChannel <- InsertJob{Items: insertItems, Collection: collection}
	}
	_, _ = decoder.Token()
	return res
}
