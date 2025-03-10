package main

import (
	"log"
	"os"
	"time"
	"time_app/config"
	"time_app/internal/infrastructure/db"
	mongo_repo "time_app/internal/infrastructure/repository/mongodb"
	usecase "time_app/internal/use_case"
	"time_app/internal/utils"
)

const (
	ExitSuccess = 0
	ExitError   = 1
)

func main() {
	config, err := config.LoadConfig()
	if err != nil {
		log.Printf("Сonfig error, %v", err)
	}

	resource, err := db.InitResource(config)
	if err != nil {
		panic(err)
	}

	intervalRepo := mongo_repo.NewIntervalRepository(resource)
	timeAllRepo := mongo_repo.NewTimeAllRepository(resource)
	timeDayRepo := mongo_repo.NewTimeDayRepository(resource)

	uc := usecase.NewTimeCollapsUseCase(resource, intervalRepo, timeAllRepo, timeDayRepo)

	context, cancel := utils.InitContext(15 * time.Second)
	defer cancel()

	resultErr := uc.TimeCollapsing(context)
	if resultErr != nil {
		os.Exit(ExitError)
	}
	os.Exit(ExitSuccess)
}
