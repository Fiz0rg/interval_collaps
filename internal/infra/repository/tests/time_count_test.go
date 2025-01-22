package test

import (
	"context"
	"fmt"

	// "runtime/pprof"
	"testing"
	"time"
	"time_app/internal/domain/model"
	"time_app/internal/infra/db"
	"time_app/internal/infra/repository"
	mongo_repo "time_app/internal/infra/repository/mongodb"
	"time_app/internal/infra/repository/tests/fixture"
	usecase "time_app/internal/use_case"
	"time_app/internal/utils"
	test_config "time_app/test"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/bson"
)

// func WriteHeapProfile() {
// 	f, err := os.Create("heap.prof")
// 	if err != nil {
// 		log.Fatal("could not create memory profile: ", err)
// 	}
// 	defer f.Close()

// 	if err := pprof.WriteHeapProfile(f); err != nil {
// 		log.Fatal("could not write heap profile: ", err)
// 	}
// 	log.Println("Heap profile written to heap.prof")
// }

// func startCPUProfile() {
// 	f, err := os.Create("cpu.prof")
// 	if err != nil {
// 		log.Fatal("could not create CPU profile: ", err)
// 	}
// 	if err := pprof.StartCPUProfile(f); err != nil {
// 		log.Fatal("could not start CPU profile: ", err)
// 	}
// 	log.Println("Started CPU profiling")
// }
// func stopCPUProfile() {
// 	pprof.StopCPUProfile()
// 	log.Println("Stopped CPU profiling")
// }

// go test -run ^TestTimeCollapsing$ ./internal/infra/repository/tests -v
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
	filteredInterval := repository.FilterIntervalsEqualPipeline(intervals)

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

// func TestTimeCount(t *testing.T) {
// 	ctx, cancel := repository.InitContext(100 * time.Second)
// 	defer cancel()

// 	db := test_config.TestDB

// 	require.NotNil(t, db, "Database connection should not be nil")

// 	defer t.Cleanup(func() {
// 		time.Sleep(10 * time.Microsecond)
// 		test_config.CleanupTestData(db)
// 	})
// 	expectedTimeDay, expectedTimeAll := setupTestData(db, ctx)
// 	countTimeRepo := mongodb.NewCountTimeRepository(db)

// 	err := countTimeRepo.TimeCalculation()

// 	assert.NoError(t, err, "TimeCalculation method should be without errors")
// 	resultTimeAll := getTimeAllRecords(ctx, db, t)
// 	resultTimeDay := getTimeDayRecords(ctx, db, t)
// 	intervalListAfterCount := getIntervalsRecords(ctx, db, t)

// 	checkTimeAll(t, expectedTimeAll, resultTimeAll)
// 	checkTimeDay(t, expectedTimeDay, resultTimeDay)

// 	assert.Empty(t, intervalListAfterCount, "Intervals list after repo should be empty")
// }

// func checkTimeDay(t *testing.T, expectedTimeDay []model.TimeDay, resultTimeDay []model.TimeDay) {
// 	check, expected, result := checkEqualTimeDay(expectedTimeDay, resultTimeDay)
// 	errString := fmt.Sprintf("TIMEDAY Exepcted %v not equal with result %v", expected, result)
// 	assert.Equal(t, check, true, errString)
// }

// func checkTimeAll(t *testing.T, expectedTimeAll []model.TimeAll, resultTimeAll []model.TimeAll) {
// 	check, expected, result := checkEqualTimeAll(expectedTimeAll, resultTimeAll)
// 	errString := fmt.Sprintf("TIMEALL Exepcted %v not equal with result %v", expected, result)
// 	assert.Equal(t, true, check, errString)
// }

// func setupTestData(db *db.Resource, ctx context.Context) ([]model.TimeDay, []model.TimeAll) {
// 	var wg sync.WaitGroup

// 	insertChannel := make(chan fixture.InsertJob, 1)
// 	numWorkers := 1
// 	for i := 0; i < numWorkers; i++ {
// 		wg.Add(1)
// 		go func() {
// 			defer wg.Done()
// 			fixture.Worker(ctx, insertChannel)
// 		}()
// 	}

// 	userList := fixture.CreateUsersFromJsonFile(db, ctx, insertChannel)
// 	categoryList := fixture.CreateCategoriesFromJsonFile(db, ctx, insertChannel)

// 	timeDayChan := make(chan []model.TimeDay)
// 	timeAllChan := make(chan []model.TimeAll)
// 	intervalChan := make(chan []model.Interval)

// 	wg.Add(1)
// 	go func() {
// 		defer wg.Done()
// 		intervals := fixture.CreateIntervalsFromJsonFile(db, ctx, insertChannel)
// 		intervalChan <- intervals
// 		close(intervalChan)
// 	}()
// 	wg.Wait()
// 	intervals := <-intervalChan

// 	wg.Add(2)
// 	go func() {
// 		defer wg.Done()
// 		timeDay := fixture.CreateManyTimeDay(db, ctx, intervals, insertChannel)
// 		timeDayChan <- timeDay
// 		close(timeDayChan)
// 	}()

// 	go func() {
// 		defer wg.Done()
// 		timeAll := fixture.CreateManyTimeAll(db, ctx, &userList, &categoryList, insertChannel)
// 		timeAllChan <- timeAll
// 		close(timeAllChan)
// 	}()

// 	timeAll := <-timeAllChan
// 	timeDay := <-timeDayChan
// 	close(insertChannel)
// 	wg.Wait()
// 	arrangeTimeAll, arrangeTimeDay := getArrangeResult(intervals, timeAll, timeDay)
// 	return arrangeTimeDay, arrangeTimeAll
// }
