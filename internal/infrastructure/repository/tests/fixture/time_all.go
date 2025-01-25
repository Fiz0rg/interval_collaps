package fixture

import (
	"context"
	"fmt"

	// "math/rand"
	"time_app/internal/domain/model"
	"time_app/internal/infrastructure/db"
	mongo_repo "time_app/internal/infrastructure/repository/mongodb"
)

// func defaultTimeAll(user *model.User, category *model.Category) *model.TimeAll {
// 	t := model.TimeAll{
// 		UUID:         GenUUID(),
// 		UserUUID:     user.UUID,
// 		CategoryUUID: category.UUID,
// 		TimeTotal:    int64(rand.Intn(1000)),
// 	}
// 	return &t
// }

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
	intervalList []model.Interval,
	chn chan InsertJob,
) []model.TimeAll {

	copyIntervals := make([]model.Interval, len(intervalList))
	copy(copyIntervals, intervalList)
	copyIntervals = mongo_repo.FilterIntervalsEqualPipeline(copyIntervals)

	batchSize := 100_000

	itemList := make([]interface{}, 0, batchSize)
	timeAllMap := make(map[string]model.TimeAll)

	res := make([]model.TimeAll, 0, (len(copyIntervals)))
	collection := resource.DB.Collection("TimeAll")

	indexItems := []string{"user_uuid", "category_uuid"}
	createIndex(collection, indexItems...)
	for _, interval := range copyIntervals {
		key := fmt.Sprintf("%v:%v", interval.UserUUID, interval.CategoryUUID)
		if item, exist := timeAllMap[key]; exist {
			item.TimeTotal += *interval.EndAt - interval.StartedAt
			timeAllMap[key] = item
		} else {
			newObj := model.TimeAll{
				UUID:         "",
				UserUUID:     interval.UserUUID,
				CategoryUUID: interval.CategoryUUID,
				TimeTotal:    *interval.EndAt - interval.StartedAt,
			}
			timeAllMap[key] = newObj
		}

		if len(timeAllMap) == batchSize {
			for key, value := range timeAllMap {
				itemList = append(itemList, value)
				delete(timeAllMap, key)
			}

			chn <- InsertJob{Collection: collection, Items: itemList}
			itemList = itemList[:0]
		}

	}

	if len(itemList) != 0 {
		for key, value := range timeAllMap {
			itemList = append(itemList, value)
			delete(timeAllMap, key)
		}

		chn <- InsertJob{Collection: collection, Items: itemList}
	}
	itemList = nil
	return res
}
