package main

import (
	"log"
	"time"
	"time_app/config"
	"time_app/internal/infrastructure/db"
	mongo_repo "time_app/internal/infrastructure/repository/mongodb"
	usecase "time_app/internal/use_case"
	"time_app/internal/utils"
)

func main() {
	config, err := config.LoadConfig()
	if err != nil {
		log.Printf("Something wrong with config, %v", err)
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
		log.Printf("(MAKE IT IN LOGGER NEXT) Err in main func time collapsing %v", resultErr)
	}

}
