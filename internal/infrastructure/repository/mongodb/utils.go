package repository

import (
	"time_app/internal/domain/model"
)

func FilterIntervalsEqualPipeline(rawIntervalList []model.Interval) []model.Interval {
	res := make([]model.Interval, 0, len(rawIntervalList))
	for _, interval := range rawIntervalList {
		if interval.EndAt != nil {
			res = append(res, interval)
		}
	}
	return res
}
