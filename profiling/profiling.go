package profiling

import (
	"log"
	"os"
	"runtime/pprof"
)

func WriteHeapProfile() {
	f, err := os.Create("heap.prof")
	if err != nil {
		log.Fatal("could not create memory profile: ", err)
	}
	defer f.Close()

	if err := pprof.WriteHeapProfile(f); err != nil {
		log.Fatal("could not write heap profile: ", err)
	}
	log.Println("Heap profile written to heap.prof")
}

func startCPUProfile() {
	f, err := os.Create("cpu.prof")
	if err != nil {
		log.Fatal("could not create CPU profile: ", err)
	}
	if err := pprof.StartCPUProfile(f); err != nil {
		log.Fatal("could not start CPU profile: ", err)
	}
	log.Println("Started CPU profiling")
}
func stopCPUProfile() {
	pprof.StopCPUProfile()
	log.Println("Stopped CPU profiling")
}
