package api

import (
"log"
"os"
"strconv"
"time"
)

func RunWorker(s *Store) {
	// configuration via env
	intervalStr := os.Getenv("WORKER_INTERVAL_SEC")
	if intervalStr == "" {
		intervalStr = "30" // default every 30s for demo
	}
	interval, err := strconv.Atoi(intervalStr)
	if err != nil {
		interval = 30
	}
	markDaysStr := os.Getenv("WORKER_MARK_DAYS")
	if markDaysStr == "" {
		markDaysStr = "7"
	}
	markDays, _ := strconv.Atoi(markDaysStr)

	ticker := time.NewTicker(time.Duration(interval) * time.Second)
	defer ticker.Stop()
	for {
		<-ticker.C
		count, err := s.MarkOldAsDone(markDays)
		if err != nil {
			log.Println("worker: error marking old todos:", err)
			continue
		}
		if count > 0 {
			log.Printf("worker: marked %d old todos as done\n", count)
		}
	}
}