package main

import (
	"log"
	"time_app/config"
	"time_app/internal/infra/db"
	"time_app/internal/infra/repository/mongodb"
	usecase "time_app/internal/use_case"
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

	intervalRepo := repository.NewIntervalRepository(resource)
	timeAllRepo := repository.NewTimeAllRepository(resource)
	timeDayRepo := repository.NewTimeDayRepository(resource)

	uc := usecase.NewTimeCollapsUseCase(resource, intervalRepo, timeAllRepo, timeDayRepo)
	result := uc.TimeCollapsing()

}
