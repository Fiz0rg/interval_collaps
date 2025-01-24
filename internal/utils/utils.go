package utils

import (
	"context"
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

func GetRootDir(filename string) string {
	rootDir := filepath.Join(filepath.Dir(filename), "../")
	absPath, err := filepath.Abs(rootDir)
	if err != nil {
		logger.LoggerInstance.Error("Failed to get absolute path",
			zap.Error(err),
		)
	}
	return absPath
}
