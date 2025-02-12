package usecase

import (
	"context"
	"fmt"
	"runtime"
	"sync"
	"time"
	"time_app/internal/domain/model"
	"time_app/internal/dto"
	"time_app/internal/infrastructure/db"
	repository "time_app/internal/infrastructure/repository/mongodb"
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

	bufferSize := runtime.NumCPU()

	intervalChan := make(chan []model.Interval, bufferSize)
	timeDayMapForUpdateCollection := make(chan map[string]model.TimeDay, bufferSize)
	timeAllMapForUpdateCollection := make(chan map[string]dto.UserCategoryDTO, bufferSize)

	var mainWg sync.WaitGroup
	var workerWg sync.WaitGroup

	mainWg.Add(1)
	go func() {
		defer mainWg.Done()
		uc.intervalRepo.GetIntervals(ctx, intervalChan)
		close(intervalChan)
	}()

	mainWg.Add(1)
	go func() {
		defer mainWg.Done()

		for intervalBatch := range intervalChan {
			workerWg.Add(3)
			go func(batch []model.Interval) {
				defer workerWg.Done()
				intervalsUUID := func() []string {
					res := make([]string, 0, len(batch))
					for _, i := range batch {
						res = append(res, i.UUID)
					}
					return res
				}
				uc.intervalRepo.DeleteUnnecessaryIntervals(ctx, intervalsUUID())
			}(append([]model.Interval{}, intervalBatch...))

			go func(batch []model.Interval) {
				defer workerWg.Done()
				timeDayMapForUpdateCollection <- calcualteIntervalsForTimeDay(batch)
			}(append([]model.Interval{}, intervalBatch...))

			go func(batch []model.Interval) {
				defer workerWg.Done()
				timeAllMapForUpdateCollection <- calcualteIntervalsForTimeAll(batch)
			}(append([]model.Interval{}, intervalBatch...))
		}
		workerWg.Wait()
		close(timeDayMapForUpdateCollection)
		close(timeAllMapForUpdateCollection)
	}()

	mainWg.Add(1)
	go func() {
		defer mainWg.Done()
		for timeDayBatch := range timeDayMapForUpdateCollection {
			uc.timeDayRepo.UpdateTimeDayCollection(ctx, timeDayBatch)
		}
	}()

	mainWg.Add(1)
	go func() {
		defer mainWg.Done()
		for timeAllBatch := range timeAllMapForUpdateCollection {
			uc.timeAllRepo.UpdateTimeAllCollection(ctx, timeAllBatch)
		}
	}()

	mainWg.Wait()
	return nil
}

func calcualteIntervalsForTimeAll(intervals []model.Interval) map[string]dto.UserCategoryDTO {
	userCategoryMap := make(map[string]dto.UserCategoryDTO)

	for _, i := range intervals {
		key := i.UserUUID + i.CategoryUUID
		if item, exists := userCategoryMap[key]; exists {
			item.TotalIntervalTime += *i.EndAt - i.StartedAt
			userCategoryMap[key] = item

		} else {
			newItem := dto.UserCategoryDTO{
				UserUUID:          i.UserUUID,
				CategoryUUID:      i.CategoryUUID,
				TotalIntervalTime: *i.EndAt - i.StartedAt,
			}
			userCategoryMap[key] = newItem
		}
	}
	return userCategoryMap
}

func calcualteIntervalsForTimeDay(intervals []model.Interval) map[string]model.TimeDay {
	truncateToDay := func(ts int64) int64 {
		return ts - ts%(24*60*60)
	}

	userTimeDays := make(map[string]model.TimeDay)
	for _, interval := range intervals {
		t := time.Unix(interval.StartedAt, 0)
		year, month, day := t.Date()
		key := fmt.Sprintf("%v:%v:%v", interval.UserUUID, interval.CategoryUUID, truncateToDay(interval.StartedAt))

		if item, exist := userTimeDays[key]; exist {
			item.TimeTotal += int(*interval.EndAt - interval.StartedAt)
			userTimeDays[key] = item
		} else {
			td := time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
			timeDay := td.Unix()
			newItem := model.TimeDay{
				UserUUID:     interval.UserUUID,
				CategoryUUID: interval.CategoryUUID,
				TimeDay:      timeDay,
				TimeTotal:    int(*interval.EndAt - interval.StartedAt),
			}
			userTimeDays[key] = newItem
		}
	}
	return userTimeDays
}
