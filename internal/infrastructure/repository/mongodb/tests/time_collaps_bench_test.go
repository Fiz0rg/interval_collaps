package mongo_repo_test

import (
	"log"
	"os"
	"runtime"
	"runtime/debug"
	"sync"
	"testing"
	"time"
	"time_app/infra/profiling"
	repository "time_app/internal/infrastructure/repository/mongodb"
	"time_app/internal/infrastructure/repository/mongodb/tests/fixture"
	usecase "time_app/internal/use_case"
	"time_app/internal/utils"
	test_config "time_app/test"

	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/mongo"
)

// go test -benchmem -v -bench=^BenchmarkTimeCollaps$ -cpuprofile=cpu.out -memprofile=mem.prof -run=^$ ./internal/infrastructure/repository/mongodb/tests
func BenchmarkTimeCollaps(b *testing.B) {
	profiling.StartCPUProfile()
	debug.SetTraceback("all")
	os.Setenv("GODEBUG", "gctrace=1")
	debug.SetGCPercent(-1)
	debug.SetMemoryLimit(2 * 1024 * 1024 * 1024)

	context, cancel := utils.InitContext(100 * time.Second)
	defer cancel()

	db := test_config.TestDB
	require.NotNil(b, db, "Database connection should not be nil")

	defer b.Cleanup(func() {
		time.Sleep(10 * time.Microsecond)
		test_config.CleanupTestData(db)
	})

	insertChan := make(chan fixture.InsertJob, 5)
	var wg sync.WaitGroup

	workers := runtime.NumCPU()
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for job := range insertChan {
				fixture.Worker(context, job)
			}
		}()
	}

	t := time.Now()
	fixture.CreateUsersFromJsonFile(db, context, insertChan)
	fixture.CreateCategoriesFromJsonFile(db, context, insertChan)

	fixture.CreateIntervalsFromJsonFile(db, context, insertChan)
	log.Printf("TIME SINCE %v", time.Since(t))

	ci := func(collection *mongo.Collection, indexList []string) {
		repository.CreateIndex(collection, indexList...)
	}

	ci(db.DB.Collection("TimeDay"), []string{"user_uuid", "category_uuid"})
	ci(db.DB.Collection("TimeAll"), []string{"user_uuid", "category_uuid"})

	close(insertChan)
	wg.Wait()

	intervalRepo := repository.NewIntervalRepository(db)
	timeDayRepo := repository.NewTimeDayRepository(db)
	timeAllRepo := repository.NewTimeAllRepository(db)

	log.Print("START WORK REPO")
	repo_start := time.Now()
	uc := usecase.NewTimeCollapsUseCase(db, intervalRepo, timeAllRepo, timeDayRepo)
	uc.TimeCollapsing(context)
	log.Printf("Repo work time %v", time.Since(repo_start))

	profiling.WriteHeapProfile()
	profiling.StopCPUProfile()
}
