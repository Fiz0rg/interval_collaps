package test

import (
	"fmt"
	"sort"
	"time_app/app/repository/model"
)

// Equal filter for interval repo pipeline
func filterIntervalsEqualPipeline(rawIntervalList []model.Interval) []model.Interval {
	intervalMap := make(map[string][]model.Interval)
	for _, interval := range rawIntervalList {
		if interval.EndAt != nil {
			groupKey := interval.UserUUID + "_" + interval.CategoryUUID
			intervalMap[groupKey] = append(intervalMap[groupKey], interval)
		}
	}

	var result []model.Interval
	for _, intervals := range intervalMap {
		sort.Slice(intervals, func(i, j int) bool {
			return intervals[i].StartedAt < intervals[j].StartedAt
		})

		result = append(result, intervals[:len(intervals)-1]...)
	}
	return result
}

// func readFile(filename string) []interface{} {
// 	fp := getFilePath(filename)
// 	file, err := os.Open(fp)
// 	if err != nil {
// 		log.Printf("error opening file %s: %v", filename, err)
// 	}
// 	defer func() {
// 		log.Printf("CLOSE FILE %v", filename)
// 		file.Close()
// 	}()

// 	decoder := json.NewDecoder(file)
// 	_, err = decoder.Token() // [
// 	if err != nil {
// 		log.Printf("Decode file %v error", filename)
// 	}

// 	res := make([]interface{}, 0)
// 	for decoder.More() {
// 		var item interface{}
// 		err = decoder.Decode(&item)
// 		if err != nil {
// 			log.Printf("Decode item %v error", err)
// 		}
// 		res = append(res, item)
// 	}

// 	_, err = decoder.Token() // ]

// 	return res
// }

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
