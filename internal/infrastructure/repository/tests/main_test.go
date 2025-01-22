package test

import (
	"os"
	"testing"
	"time_app/infra/logger"
	test_config "time_app/test"

	"go.uber.org/zap"
)

func TestMain(m *testing.M) {
	logger := logger.GetLogger()
	err := test_config.InitTestDB()
	if err != nil {
		logger.Error("Database connect error",
			zap.Error(err),
		)
	}
	code := m.Run()

	os.Exit(code)

}
