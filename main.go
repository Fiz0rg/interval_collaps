package main

import (
	"log"
	"time"
	"time_app/app"
)

func main() {
	t := time.Now()
	a := app.RepoInit()
	log.Printf("REPO INIT, %v", time.Since(t))
	a.TimeCalculation()
}
