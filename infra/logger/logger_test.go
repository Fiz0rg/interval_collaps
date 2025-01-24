package logger_test

import (
	"sync"
	"testing"
	"time_app/infra/logger"

	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
)

// go test -run ^TestLoggerSingleton$ ./infra/logger -v
func TestLoggerSingleton(t *testing.T) {
	const goroutines = 10
	results := make(chan *zap.Logger, goroutines)

	var wg sync.WaitGroup
	wg.Add(goroutines)

	for i := 0; i < goroutines; i++ {
		go func() {
			defer wg.Done()
			results <- logger.GetLogger()
		}()
	}

	wg.Wait()
	close(results)

	var firstLogger *zap.Logger
	for l := range results {
		if firstLogger == nil {
			firstLogger = l
		} else {
			assert.Equal(t, firstLogger, l, "Logger is not a singleton under concurrency")
		}
	}
}
