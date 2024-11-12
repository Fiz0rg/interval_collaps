package repository

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"
)

func InitContext(timeout time.Duration) (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	return ctx, cancel
}

func IntPtr(i int64) *int64 {
	return &i
}

func Logger() (*log.Logger, *os.File, error) {
	logFile, err := os.OpenFile("../../logfile.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to open log file: %v", err)
	}
	logger := log.New(logFile, "ERROR: ", log.Ldate|log.Ltime|log.Lshortfile)
	return logger, logFile, nil
}
