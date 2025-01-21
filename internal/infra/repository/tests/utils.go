package test

import (
	"fmt"
	"time_app/internal/domain/model"
)

func checkEqualTimeAll(expectedTimeAll []model.TimeAll, resultTimeAll []model.TimeAll) (bool, model.TimeAll, model.TimeAll) {
	expectedMap := make(map[string]model.TimeAll, 0)
	for _, item := range expectedTimeAll {
		key := fmt.Sprintf("%v:%v", item.UserUUID, item.CategoryUUID)
		expectedMap[key] = item
	}

	for _, item := range resultTimeAll {
		key := fmt.Sprintf("%v:%v", item.UserUUID, item.CategoryUUID)
		if expectedMap[key] != item {
			return false, expectedMap[key], item
		}
	}
	return true, model.TimeAll{}, model.TimeAll{}
}

func checkEqualTimeDay(expectedTimeDay []model.TimeDay, resultTimeDay []model.TimeDay) (bool, model.TimeDay, model.TimeDay) {
	expectedMap := make(map[string]model.TimeDay)
	for _, item := range expectedTimeDay {
		key := fmt.Sprintf("%v:%v:%v", item.UserUUID, item.CategoryUUID, item.TimeDay)
		expectedMap[key] = item
	}

	for _, item := range resultTimeDay {
		key := fmt.Sprintf("%v:%v:%v", item.UserUUID, item.CategoryUUID, item.TimeDay)
		if expectedMap[key] != item {
			return false, expectedMap[key], item
		}
	}
	return true, model.TimeDay{}, model.TimeDay{}
}
