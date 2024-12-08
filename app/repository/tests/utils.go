package test

import (
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"runtime"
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

func getFilePath(filename string) string {
	_, currentFilePath, _, _ := runtime.Caller(0)
	execDir := filepath.Dir(currentFilePath)
	filePath := filepath.Join(execDir, filename)

	return filePath
}

func readFile(filename string) ([]byte, error) {
	fp := getFilePath(filename)
	file, err := os.Open(fp)
	if err != nil {
		return nil, fmt.Errorf("error opening file %s: %v", filename, err)
	}
	defer func() {
		log.Printf("CLOSE FILE %v", filename)
		file.Close()
	}()

	return io.ReadAll(file)
}
