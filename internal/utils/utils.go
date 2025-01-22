package utils

import (
	"context"
	"log"
	"path/filepath"
	"runtime"
	"time"
)

func InitContext(timeout time.Duration) (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	return ctx, cancel
}

func IntPtr(i int64) *int64 {
	return &i
}

func GetRootDir() string {
	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		log.Fatalf("(MAKE IT IN LOGGER) Failed to get caller information")
	}
	// Переходим на уровень выше относительно файла
	rootDir := filepath.Join(filepath.Dir(filename), "../")
	absPath, err := filepath.Abs(rootDir)
	if err != nil {
		log.Fatalf("(MAKE IT IN LOGGER) Failed to get absolute path: %v", err)
	}
	return absPath
}
