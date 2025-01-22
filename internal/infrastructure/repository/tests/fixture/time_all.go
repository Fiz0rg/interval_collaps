package fixture

import (
	"context"
	// "go.mongodb.org/mongo-driver/bson"
	// "log"
	"math/rand"
	"time_app/infra/logger"
	"time_app/internal/domain/model"
	"time_app/internal/infrastructure/db"

	"go.uber.org/zap"
)

func defaultTimeAll(user *model.User, category *model.Category) *model.TimeAll {
	t := model.TimeAll{
		UUID:         GenUUID(),
		UserUUID:     user.UUID,
		CategoryUUID: category.UUID,
		TimeTotal:    int64(rand.Intn(1000)),
	}
	return &t
}

func CreateArrangeTimeAllList(context context.Context, db *db.Resource, categoryList []model.Category) []model.TimeAll {
	timeAllList := make([]model.TimeAll, 0, len(categoryList))
	for _, category := range categoryList {
		item := model.TimeAll{
			UUID:         "",
			UserUUID:     category.UserUUID,
			CategoryUUID: category.UUID,
			TimeTotal:    int64(100),
		}
		timeAllList = append(timeAllList, item)
	}

	collection := db.DB.Collection("TimeAll")
	batchSize := 50_000
	loadDataToDatabase(context, timeAllList, collection, batchSize)

	return timeAllList
}

func CreateManyTimeAll(
	resource *db.Resource,
	ctx context.Context,
	userList *[]model.User,
	categoryList *[]model.Category,
	chn chan InsertJob,
) []model.TimeAll {
	logger := logger.GetLogger()
	if len(*userList) == 0 {
		logger.Panic("User list len == 0 error",
			zap.String("context", "fixture CreateManyTimeAll"),
		)
	}

	batchSize := 100_000
	itemList := make([]interface{}, 0, batchSize)
	res := make([]model.TimeAll, 0, (len(*userList) * len(*categoryList)))
	collection := resource.DB.Collection("TimeAll")

	indexItems := []string{"user_uuid", "category_uuid"}
	createIndex(collection, indexItems...)
	for _, user := range *userList {
		for _, category := range *categoryList {
			obj := defaultTimeAll(&user, &category)
			itemList = append(itemList, *obj)
			res = append(res, *obj)

			if len(itemList) == batchSize {
				chn <- InsertJob{itemList, collection}
				itemList = itemList[:0]
			}
		}
	}
	if len(itemList) != 0 {
		chn <- InsertJob{itemList, collection}
	}
	itemList = nil
	return res
}
