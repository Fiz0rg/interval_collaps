package profiling

import (
	"log"
	"os"
	"runtime/pprof"
	"time_app/infra/logger"

	"go.uber.org/zap"
)

func WriteHeapProfile() {
	logger := logger.GetLogger()
	f, err := os.Create("heap.prof")
	if err != nil {
		logger.Error("Create memory profile error (WriteHeapProfile)",
			zap.Error(err),
		)
	}
	defer f.Close()

	if err := pprof.WriteHeapProfile(f); err != nil {
		logger.Error("Writo to memory profile error (WriteHeapProfile)",
			zap.Error(err),
		)
	}
	log.Println("Heap profile written to heap.prof")
}

func startCPUProfile() {
	logger := logger.GetLogger()
	f, err := os.Create("cpu.prof")
	if err != nil {
		logger.Error("Create CPU profile error (startCPUProfile)",
			zap.Error(err),
		)
	}
	if err := pprof.StartCPUProfile(f); err != nil {
		logger.Error("START CPU profile error (startCPUProfile)",
			zap.Error(err),
		)
	}
	log.Println("Started CPU profiling")
}
func stopCPUProfile() {
	pprof.StopCPUProfile()
	log.Println("Stopped CPU profiling")
}
