package test

import (
	"context"
	"fmt"
	"log"
	"os"
	"runtime"
	"runtime/pprof"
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

func WriteHeapProfile() {
	// Создаём файл для записи профиля памяти
	f, err := os.Create("heap.prof")
	if err != nil {
		log.Fatal("could not create memory profile: ", err)
	}
	defer f.Close()

	// Ручной запуск сборщика мусора для актуализации статистики

	// Записываем профиль памяти в файл
	if err := pprof.WriteHeapProfile(f); err != nil {
		log.Fatal("could not write heap profile: ", err)
	}
	log.Println("Heap profile written to heap.prof")
}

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

func TestTimeCount(t *testing.T) {
	ctx, cancel := repository.InitContext(100 * time.Second)
	defer cancel()

	timeout := 5 * time.Second

	go func() {
		time.Sleep(timeout)
	}()
	db := test_config.TestDB
	require.NotNil(t, db, "Database connection should not be nil")

	defer t.Cleanup(func() {
		time.Sleep(10 * time.Microsecond)
		test_config.CleanupTestData(db)
	})
	expectedTimeDay, expectedTimeAll := setupTestData(db, ctx)
	w := time.Now()
	countTimeRepo := mongodb.NewCountTimeRepository(db)

	log.Print("REPO START")
	err := countTimeRepo.TimeCalculation()
	log.Printf("Repo work time, %v", time.Since(w))

	assert.NoError(t, err, "TimeCalculation method should be without errors")
	resultTimeAll := getTimeAllRecords(ctx, db, t)
	resultTimeDay := getTimeDayRecords(ctx, db, t)
	intervalListAfterCount := getIntervalsRecords(ctx, db, t)

	checkTimeAll(t, expectedTimeAll, resultTimeAll)

	checkTimeDay(t, expectedTimeDay, resultTimeDay)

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
	t := time.Now()
	var wg sync.WaitGroup
	insertChannel := make(chan fixture.InsertJob, 16)
	numWorkers := runtime.NumCPU()
	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			fixture.Worker(ctx, insertChannel)
		}()
	}

	userList := fixture.CreateUsersFromJsonFile(db, ctx, insertChannel)
	categoryList := fixture.CreateCategoriesFromJsonFile(db, ctx, insertChannel)

	intervalChan := make(chan []model.Interval)
	timeDayChan := make(chan []model.TimeDay)
	timeAllChan := make(chan []model.TimeAll)

	wg.Add(3)

	go func() {
		defer wg.Done()
		intervals := fixture.CreateIntervalsFromJsonFile(db, ctx, insertChannel)
		intervalChan <- intervals
		close(intervalChan)
	}()
	go func() {

		defer wg.Done()
		timeDay := fixture.CreateManyTimeDay(db, ctx, &userList, &categoryList, insertChannel)
		timeDayChan <- timeDay
		close(timeDayChan)
	}()

	go func() {

		defer wg.Done()
		timeAll := fixture.CreateManyTimeAll(db, ctx, &userList, &categoryList, insertChannel)
		timeAllChan <- timeAll
		close(timeAllChan)
	}()

	intervals := <-intervalChan
	timeAll := <-timeAllChan
	timeDay := <-timeDayChan
	close(insertChannel)

	wg.Wait()
	log.Printf("TIME SETUP DATA, %v", time.Since(t))
	log.Print("WE DONE>? HEWQJBDSA:KJDB:SAKJDBSA:KJDBSAKJDBSAJ:kb")
	arrangeTimeAll, arrangeTimeDay := getArrangeResult(intervals, timeAll, timeDay)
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

	decodedItems := make([]model.Interval, 0, 10_000)
	err = records.All(ctx, &decodedItems)
	assert.NoError(t, err, "Failed to decode intervals")
	log.Printf("LEN ARR INTERVALs, %v", len(decodedItems))
	return decodedItems
}

func getTimeAllRecords(ctx context.Context, resource *db.Resource, t *testing.T) []model.TimeAll {
	collection := resource.DB.Collection("TimeAll")
	records, err := collection.Find(ctx, bson.M{})
	assert.NoError(t, err, "Failed to find TimeAll")

	res := make([]model.TimeAll, 0, 5_000_000)

	err = records.All(ctx, &res)
	assert.NoError(t, err, "Failed to decode TimeAll")
	WriteHeapProfile()
	log.Printf("LEN ARR TimeAll, %v", len(res))
	return res
}

func getTimeDayRecords(ctx context.Context, db *db.Resource, t *testing.T) []model.TimeDay {
	c := db.DB.Collection("TimeDay")
	stmt, err := c.Find(ctx, bson.M{})
	assert.NoError(t, err, "Failed to find TimeDay")

	res := make([]model.TimeDay, 0, 5_000_000)

	err = stmt.All(ctx, &res)
	assert.NoError(t, err, "Failed to decode TimeDay")
	log.Printf("LEN ARR TimeDay, %v", len(res))
	return res
}
