package mongo_repo_test

import (
	"context"
	"fmt"

	// "runtime/pprof"
	"testing"
	"time"
	"time_app/internal/domain/model"
	"time_app/internal/infrastructure/db"
	mongo_repo "time_app/internal/infrastructure/repository/mongodb"
	"time_app/internal/infrastructure/repository/mongodb/tests/fixture"
	usecase "time_app/internal/use_case"
	"time_app/internal/utils"
	test_config "time_app/test"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/bson"
)

// go test -run ^TestTimeCollapsing$ ./internal/infrastructure/repository/tests -v
func TestTimeCollapsing(t *testing.T) {
	context, cancel := utils.InitContext(100 * time.Second)
	defer cancel()

	db := test_config.TestDB
	require.NotNil(t, db, "Database connection should not be nil")

	defer t.Cleanup(func() {
		time.Sleep(10 * time.Microsecond)
		test_config.CleanupTestData(db)
	})

	userList := fixture.CreateArrangeUserList(context, db, 2)
	categoryList := fixture.CreateArrangeCategoryList(context, db, userList, 2)
	intervalList := fixture.CreateArrangeIntervalList(context, db, categoryList)
	timeAllList := fixture.CreateArrangeTimeAllList(context, db, categoryList)
	timeDayList := fixture.CreateTimeDayList(context, db, categoryList)

	arrangeTimeAll, arrangeTimeDay := getArrangeResult(intervalList, timeAllList, timeDayList)
	intervalRepo := mongo_repo.NewIntervalRepository(db)
	timeDayRepo := mongo_repo.NewTimeDayRepository(db)
	timeAllRepo := mongo_repo.NewTimeAllRepository(db)
	uc := usecase.NewTimeCollapsUseCase(db, intervalRepo, timeAllRepo, timeDayRepo)
	err := uc.TimeCollapsing(context)
	assert.NoError(t, err, "TimeCalculation method should be without errors")

	resultTimeDay := getTimeDayRecords(context, db, t)
	resultTimeAll := getTimeAllRecords(context, db, t)
	resultIntervals := getIntervalsRecords(context, db, t)

	assert.ElementsMatch(t, resultTimeAll, arrangeTimeAll, "TimeAll result not equals")
	assert.ElementsMatch(t, resultTimeDay, arrangeTimeDay, "TimeDay result not equals")

	assert.Empty(t, resultIntervals, "Interval list should be empty after repo")
}

func getIntervalsRecords(ctx context.Context, resource *db.Resource, t *testing.T) []model.Interval {
	pipeline := mongo_repo.FormPipeline()
	collection := resource.DB.Collection("Interval")
	records, err := collection.Aggregate(ctx, pipeline)
	assert.NoError(t, err, "Failed to aggregate intervals")

	decodedItems := make([]model.Interval, 0)
	err = records.All(ctx, &decodedItems)
	assert.NoError(t, err, "Failed to decode intervals")
	return decodedItems
}

func getTimeAllRecords(ctx context.Context, resource *db.Resource, t *testing.T) []model.TimeAll {
	collection := resource.DB.Collection("TimeAll")
	records, err := collection.Find(ctx, bson.M{})
	assert.NoError(t, err, "Failed to find TimeAll")

	res := make([]model.TimeAll, 0, 5_000_000)

	err = records.All(ctx, &res)
	assert.NoError(t, err, "Failed to decode TimeAll")
	return res
}

func getTimeDayRecords(ctx context.Context, db *db.Resource, t *testing.T) []model.TimeDay {
	c := db.DB.Collection("TimeDay")
	stmt, err := c.Find(ctx, bson.M{})
	assert.NoError(t, err, "Failed to find TimeDay")

	res := make([]model.TimeDay, 0)

	err = stmt.All(ctx, &res)
	assert.NoError(t, err, "Failed to decode TimeDay")
	return res
}

func getArrangeResult(intervals []model.Interval, timeAll []model.TimeAll, timeDays []model.TimeDay) ([]model.TimeAll, []model.TimeDay) {
	filteredInterval := mongo_repo.FilterIntervalsEqualPipeline(intervals)

	ta := arrangeTimeAll(filteredInterval, timeAll)
	td := arrangeTimeDay(filteredInterval, timeDays)

	return ta, td
}

func arrangeTimeDay(intervals []model.Interval, timeDays []model.TimeDay) []model.TimeDay {
	truncateToDay := func(ts int64) int64 {
		return ts - ts%(24*60*60)
	}

	timeDayMap := make(map[string]*model.TimeDay)
	for t := range timeDays {

		key := fmt.Sprintf("%s:%s:%d", timeDays[t].UserUUID, timeDays[t].CategoryUUID, truncateToDay(timeDays[t].TimeDay))
		timeDayMap[key] = &timeDays[t]
	}

	for _, interval := range intervals {
		dayKey := fmt.Sprintf("%s:%s:%d", interval.UserUUID, interval.CategoryUUID, truncateToDay(interval.StartedAt))
		if dayEntry, exists := timeDayMap[dayKey]; exists {
			dayEntry.TimeTotal += int(*interval.EndAt) - int(interval.StartedAt)
		}
	}

	timeDays = make([]model.TimeDay, 0, len(timeDayMap))
	for _, v := range timeDayMap {
		timeDays = append(timeDays, *v)
	}
	return timeDays
}

func arrangeTimeAll(intervals []model.Interval, timeAll []model.TimeAll) []model.TimeAll {
	timeAllMap := make(map[string]*model.TimeAll)
	for i := range timeAll {
		key := fmt.Sprintf("%s:%s", timeAll[i].UserUUID, timeAll[i].CategoryUUID)
		timeAllMap[key] = &timeAll[i]
	}

	for _, i := range intervals {
		key := fmt.Sprintf("%s:%s", i.UserUUID, i.CategoryUUID)
		if timeEntry, exists := timeAllMap[key]; exists {
			timeEntry.TimeTotal += *i.EndAt - i.StartedAt
		}
	}

	res := make([]model.TimeAll, 0, len(timeAllMap))
	for _, v := range timeAllMap {
		res = append(res, *v)
	}

	return res
}
