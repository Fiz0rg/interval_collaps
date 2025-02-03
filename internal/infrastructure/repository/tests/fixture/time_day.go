package fixture

import (
	"context"
	"fmt"
	"log"
	"time"
	"time_app/internal/domain/model"
	"time_app/internal/infrastructure/db"
	mongo_repo "time_app/internal/infrastructure/repository/mongodb"
)

func CreateTimeDayList(context context.Context, db *db.Resource, categoryList []model.Category) []model.TimeDay {
	timeDayList := make([]model.TimeDay, 0, len(categoryList))
	for _, category := range categoryList {
		timeDay := model.TimeDay{
			UUID:         "",
			UserUUID:     category.UserUUID,
			CategoryUUID: category.UUID,
			TimeDay:      0,
			TimeTotal:    100,
		}
		timeDayList = append(timeDayList, timeDay)
	}

	collection := db.DB.Collection("TimeDay")
	batchSize := 50_000
	loadDataToDatabase(context, timeDayList, collection, batchSize)

	return timeDayList
}

func CreateManyTimeDay(
	resource *db.Resource,
	ctx context.Context,
	intervals []model.Interval,
	chn chan InsertJob,
) []model.TimeDay {

	copyIntervals := make([]model.Interval, len(intervals))
	copy(copyIntervals, intervals)
	copyIntervals = mongo_repo.FilterIntervalsEqualPipeline(copyIntervals)

	batchSize := 100_000
	timeDayMap := make(map[string]model.TimeDay, batchSize)

	for _, i := range copyIntervals {
		t := time.Unix(i.StartedAt, 0)
		year, month, day := t.Date()
		key := fmt.Sprintf("%v:%v:%v:%v:%v", i.UserUUID, i.CategoryUUID, year, month, day)
		if item, exist := timeDayMap[key]; exist {
			item.TimeTotal += int(*i.EndAt - i.StartedAt)
			timeDayMap[key] = item
		} else {
			td := time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
			timeDay := td.Unix()
			newItem := model.TimeDay{
				UUID:         GenUUID(),
				UserUUID:     i.UserUUID,
				CategoryUUID: i.CategoryUUID,
				TimeDay:      timeDay,
				TimeTotal:    int(*i.EndAt - i.StartedAt),
			}
			timeDayMap[key] = newItem
		}
	}

	insertList := make([]interface{}, 0, batchSize)
	log.Printf("LEN TIMEDAYMAP BEFORE %v", len(timeDayMap))
	res := make([]model.TimeDay, 0, len(timeDayMap))

	collection := resource.DB.Collection("TimeDay")
	indexItems := []string{"user_uuid", "category_uuid"}
	createIndex(collection, indexItems...)

	for _, item := range timeDayMap {
		insertList = append(insertList, item)
		res = append(res, item)

		if len(insertList) == batchSize {
			chn <- InsertJob{insertList, collection}
			insertList = insertList[:0]
		}
	}

	if len(insertList) != 0 {
		chn <- InsertJob{insertList, collection}
	}
	insertList = nil
	log.Printf("LEN TIMEDAYMAP AFTER %v", len(res))
	return res
}
