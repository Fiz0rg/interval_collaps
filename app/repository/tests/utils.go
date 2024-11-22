package test

import (
	"sort"
	"time_app/app/repository/model"
)

// Exclude one interval for every category for every user
func filterIntervalsEqualPipeline(rawIntervalList []model.Interval) []model.Interval {
	intervalMap := make(map[string][]model.Interval)
	for _, interval := range rawIntervalList {
		if interval.EndAt != nil {
			groupKey := interval.UserUUID + "_" + interval.CategoryUUID
			intervalMap[groupKey] = append(intervalMap[groupKey], interval)
		}
	}

	for key, value := range intervalMap {
		if len(value) == 1 {
			delete(intervalMap, key)
		} else if len(value) > 1 {
			sort.Slice(value, func(i, j int) bool {
				return value[i].StartedAt < value[j].StartedAt
			})
			intervalMap[key] = value[:len(value)-1]
		}
	}

	res := make([]model.Interval, 0)
	for _, i := range intervalMap {
		res = append(res, i...)
	}
	return res
}
