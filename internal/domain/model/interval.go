package model

import (
	"time"
	"time_app/internal/utils"
)

type Interval struct {
	UUID         string `bson:"uuid" json:"uuid"`
	UserUUID     string `bson:"user_uuid" json:"user_uuid"`
	CategoryUUID string `bson:"category_uuid" json:"category_uuid"`
	StartedAt    int64  `bson:"started_at" json:"started_at"`
	EndAt        *int64 `bson:"end_at,omitempty" json:"end_at,omitempty"`
}

// If the interval spans several days, we divide it by days.
func SplitIntervals(intervals []Interval) []Interval {
	var subIntervals []Interval

	for _, i := range intervals {
		start := time.Unix(i.StartedAt, 0)
		end := time.Unix(*i.EndAt, 0)

		for current := start; current.Before(end); {
			endOfDay := time.Date(current.Year(), current.Month(), current.Day(), 23, 59, 59, 0, current.Location())
			if endOfDay.After(end) {
				endOfDay = end
			}
			i := Interval{
				UUID:         i.UUID,
				UserUUID:     i.UserUUID,
				CategoryUUID: i.CategoryUUID,
				StartedAt:    current.Unix(),
				EndAt:        utils.IntPtr(endOfDay.Unix()),
			}
			subIntervals = append(subIntervals, i)
			current = endOfDay.Add(time.Second)
		}
	}
	return subIntervals
}
