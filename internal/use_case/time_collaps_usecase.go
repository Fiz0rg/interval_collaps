package usecase

import (
	"context"
	"time_app/internal/infra/db"
	"time_app/internal/infra/repository/mongodb"
)

type TimeCollapsUseCase struct {
	db           *db.Resource
	intervalRepo repository.IntervalRepository
	timeAllRepo  repository.TimeAllRepository
	timeDayRepo  repository.TimeDayRepository
}

type TimeCollapsUseCaseInterface interface {
	TimeCollapsing(context.Context) error
}

func NewTimeCollapsUseCase(
	db *db.Resource,
	intervalRepo repository.IntervalRepository,
	timeAllRepo repository.TimeAllRepository,
	timeDayRepo repository.TimeDayRepository,
) TimeCollapsUseCase {
	return TimeCollapsUseCase{
		db:           db,
		intervalRepo: intervalRepo,
		timeAllRepo:  timeAllRepo,
		timeDayRepo:  timeDayRepo,
	}
}

func (uc *TimeCollapsUseCase) TimeCollapsing(ctx context.Context) error {

	intervals := uc.intervalRepo.GetIntervals(ctx)

	return nil // DONT FORGET TO FIX
}
