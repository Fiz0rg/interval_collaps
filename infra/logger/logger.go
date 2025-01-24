package logger

import (
	"os"
	"path/filepath"
	"runtime"
	"sync"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var (
	instance       *zap.Logger
	once           sync.Once
	LoggerInstance = GetLogger()
)

func enshureFileExist(filepath string, filename string) {
	if _, err := os.Stat(filepath); os.IsNotExist(err) {
		if err := os.Mkdir(filepath, 0755); err != nil {
			panic("Failed to create logs directory: " + err.Error())
		}
	}

	if _, err := os.Stat(filename); os.IsNotExist(err) {
		file, err := os.Create(filename)
		if err != nil {
			panic("Failed to create log file: " + err.Error())
		}
		defer file.Close()
	}
}

func GetLogger() *zap.Logger {
	once.Do(func() {
		instance = initLogger()
	})
	return instance
}

func initLogger() *zap.Logger {
	config := zap.NewProductionConfig()
	logFileName := "logger.log"

	_, file, _, _ := runtime.Caller(1)
	absoluteFilePath := filepath.Dir(file)
	enshureFileExist(absoluteFilePath, logFileName)

	config.Level = zap.NewAtomicLevelAt(zapcore.DebugLevel)
	config.OutputPaths = []string{"stdout", "./logger.log"}
	config.ErrorOutputPaths = []string{"stderr"}

	logger, err := config.Build()
	if err != nil {
		panic("Failed to initialize zap logger: " + err.Error())
	}

	return logger
}
