package test

import (
	"context"
	"fmt"
	"log"
	"sync"
	"testing"
	"time"
	"time_app/app/repository"
	"time_app/app/repository/model"
	"time_app/app/repository/mongodb"
	"time_app/app/repository/tests/fixture"
	"time_app/db"
	test_config "time_app/tests"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/bson"
)

func TestTimeCount(t *testing.T) {
	ctx, cancel := repository.InitContext(100 * time.Second)
	defer cancel()
	db := test_config.TestDB
	require.NotNil(t, db, "Database connection should not be nil")

	defer t.Cleanup(func() {
		time.Sleep(10 * time.Microsecond)
		test_config.CleanupTestData(db)
	})

	log.Print("Arrange setup data")
	expectedTimeDay, expectedTimeAll := setupTestData(db, ctx)

	w := time.Now()

	countTimeRepo := mongodb.NewCountTimeRepository(db)
	log.Print("REPO START")
	err := countTimeRepo.TimeCalculation()
	assert.NoError(t, err, "TimeCalculation method should be without errors")
	log.Printf("Repo work time, %v", time.Since(w))

	resultTimeAll := getTimeAllRecords(ctx, db, t)
	resultTimeDay := getTimeDayRecords(ctx, db, t)

	intervalListAfterCount := getIntervalsRecords(ctx, db, t)

	log.Print("ASSERT 111111111111111111111")
	checkTimeAll(t, expectedTimeAll, resultTimeAll)

	log.Print("ASSERT 2222222222222222222222")
	checkTimeDay(t, expectedTimeDay, resultTimeDay)

	log.Print("ASSERT 33333333333333333333")
	assert.Empty(t, intervalListAfterCount, "Intervals list after repo should me empty")
}

func checkTimeDay(t *testing.T, expectedTimeDay []model.TimeDay, resultTimeDay []model.TimeDay) {
	check, expected, result := checkEqualTimeDay(expectedTimeDay, resultTimeDay)
	errString := fmt.Sprintf("TIMEDAY Exepcted %v not equal with result %v", expected, result)
	assert.Equal(t, check, true, errString)
}

func checkTimeAll(t *testing.T, expectedTimeAll []model.TimeAll, resultTimeAll []model.TimeAll) {
	check, expected, result := checkEqualTimeAll(expectedTimeAll, resultTimeAll)
	errString := fmt.Sprintf("TIMEALL Exepcted %v not equal with result %v", expected, result)
	assert.Equal(t, true, check, errString)
}

func setupTestData(db *db.Resource, ctx context.Context) ([]model.TimeDay, []model.TimeAll) {
	// Gorutin setup
	var wg sync.WaitGroup
	insertChannel := make(chan fixture.InsertJob, 40)

	intervalData, err := readFile("timeappdb.Interval500_20_280_v2.json")
	if err != nil {
		log.Printf("Err read file intervals, %v", err)
	}
	categoryData, err := readFile("timeappdb.Category500_20_280_v2.json")
	if err != nil {
		log.Printf("Err read file for category, %v", err)
	}
	userData, err := readFile("timeappdb.User500_20_280_v2.json")
	if err != nil {
		log.Printf("Err read file user, %v", err)
	}

	numWorkers := 8
	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			fixture.Worker(ctx, insertChannel)
		}()
	}

	intervalsChannel := make(chan []model.Interval)
	timeAllChannel := make(chan []model.TimeAll)
	timeDayChannel := make(chan []model.TimeDay)

	users := fixture.CreateUserFromJSON(db, insertChannel, userData)
	categoryList := fixture.CreateCategoryFromJSON(db, insertChannel, categoryData)
	wg.Add(1)
	go func() {
		defer func() {
			wg.Done()
		}()
		intervals := fixture.CreateIntervalsFromJSON(db, insertChannel, intervalData)
		intervalsChannel <- intervals
	}()
	wg.Add(1)
	go func() {
		defer func() {
			wg.Done()
		}()
		timeAll := fixture.CreateManyTimeAll(db, ctx, &users, &categoryList, insertChannel)
		timeAllChannel <- timeAll
	}()
	wg.Add(1)
	go func() {
		defer func() {
			wg.Done()
		}()
		timeDay := fixture.CreateManyTimeDay(db, ctx, &users, &categoryList, insertChannel)
		timeDayChannel <- timeDay
	}()

	arrangeIntervslList := <-intervalsChannel
	arrangeTimeAllList := <-timeAllChannel
	arrangeTimeDayList := <-timeDayChannel
	close(insertChannel)
	wg.Wait()
	users = nil
	categoryList = nil
	arrangeTimeAll, arrangeTimeDay := getArrangeResult(arrangeIntervslList, arrangeTimeAllList, arrangeTimeDayList)
	arrangeIntervslList = nil

	return arrangeTimeDay, arrangeTimeAll
}

func getArrangeResult(intervals []model.Interval, timeAll []model.TimeAll, timeDays []model.TimeDay) ([]model.TimeAll, []model.TimeDay) {
	filteredInterval := filterIntervalsEqualPipeline(intervals)

	ta := arrangeTimeAll(filteredInterval, timeAll)
	td := arrangeTimeDay(filteredInterval, timeDays)

	return ta, td
}

func arrangeTimeDay(filteredInterval []model.Interval, timeDays []model.TimeDay) []model.TimeDay {
	splittedIntervalsByDays := mongodb.SplitIntervals(filteredInterval)

	truncateToDay := func(ts int64) int64 {
		return ts - ts%(24*60*60)
	}

	timeDayMap := make(map[string]*model.TimeDay)
	for t := range timeDays {
		key := fmt.Sprintf("%s:%s:%d", timeDays[t].UserUUID, timeDays[t].CategoryUUID, truncateToDay(timeDays[t].TimeDay))
		timeDayMap[key] = &timeDays[t]
	}

	for _, interval := range splittedIntervalsByDays {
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
	return timeAll
}

func getIntervalsRecords(ctx context.Context, resource *db.Resource, t *testing.T) []model.Interval {
	pipeline := mongodb.FormPipeline()
	collection := resource.DB.Collection("Interval")
	records, err := collection.Aggregate(ctx, pipeline)
	assert.NoError(t, err, "Failed to aggregate intervals")

	var decodeItems []model.Interval
	err = records.All(ctx, &decodeItems)
	assert.NoError(t, err, "Failed to decode intervals")

	return decodeItems
}

func getTimeAllRecords(ctx context.Context, resource *db.Resource, t *testing.T) []model.TimeAll {
	collection := resource.DB.Collection("TimeAll")
	records, err := collection.Find(ctx, bson.M{})
	assert.NoError(t, err, "Failed to find TimeAll")

	var res []model.TimeAll
	err = records.All(ctx, &res)
	assert.NoError(t, err, "Failed to decode TimeAll")

	return res
}

func getTimeDayRecords(ctx context.Context, db *db.Resource, t *testing.T) []model.TimeDay {
	c := db.DB.Collection("TimeDay")
	stmt, err := c.Find(ctx, bson.M{})
	assert.NoError(t, err, "Failed to find TimeDay")

	var res []model.TimeDay
	err = stmt.All(ctx, &res)
	assert.NoError(t, err, "Failed to decode TimeDay")
	return res
}
