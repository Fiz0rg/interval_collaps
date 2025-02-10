package utils

import (
	"context"
	"os"
	"path/filepath"
	"time"
	"time_app/infra/logger"

	"go.uber.org/zap"
)

func InitContext(timeout time.Duration) (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	return ctx, cancel
}

func IntPtr(i int64) *int64 {
	return &i
}

// Get full path start from root dir
func GetFullFilePath(filename string) string {
	rootDir := filepath.Join(filepath.Dir(filename), "../")
	absPath, err := filepath.Abs(rootDir)
	if err != nil {
		logger.LoggerInstance.Error("Failed to get absolute path",
			zap.Error(err),
		)
	}
	return absPath
}

func GetRootDir() string {
	currentDir, _ := os.Getwd()
	for {
		if _, err := os.Stat(filepath.Join(currentDir, "go.mod")); err == nil {
			return currentDir
		}
		parentDir := filepath.Dir(currentDir)
		if parentDir == currentDir {
			break
		}
		currentDir = parentDir
	}
	return ""
}
