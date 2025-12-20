package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
	"wal/core"
)

func main() {
	w, err := core.NewWal()
	if err != nil {
		panic(err)
	}

	var mu sync.Mutex

	fmt.Println("Starting WAL randomization test...")

	actions := []core.ActionType{
		core.ActionPut,
		core.ActionUpdate,
		core.ActionDelete,
	}

	go func() {
		reportTicker := time.NewTicker(10 * time.Second)
		defer reportTicker.Stop()

		for range reportTicker.C {
			fmt.Println("\n--- [10s REPORT] Current WAL Segments ---")

			mu.Lock()
			segments, err := w.ListSegements()
			mu.Unlock()

			if err != nil {
				fmt.Println("Error while reading segments:", err)
				continue
			}

			if len(segments) == 0 {
				fmt.Println("No segments found.")
			} else {
				for i, segmentPath := range segments {
					fmt.Printf("%d. %s\n", i+1, segmentPath)
				}
			}
			fmt.Println("------------------------------------------")
		}
	}()

	writeTicker := time.NewTicker(10 * time.Millisecond)
	defer writeTicker.Stop()

	for range writeTicker.C {
		// Prepare random data
		randomAction := actions[rand.Intn(len(actions))]
		randomKey := fmt.Sprintf("user_%d", rand.Intn(10))
		randomValue := fmt.Sprintf("val_%d", rand.Intn(1000))

		logEntry := core.LogEntry{
			Action: randomAction,
			Key:    randomKey,
		}
		if randomAction != core.ActionDelete {
			logEntry.Value = randomValue
		}

		// Thread-safe write
		mu.Lock()
		if err := w.Write(logEntry); err != nil {
			fmt.Println("Error writing to WAL:", err)
		}
		mu.Unlock()
	}
}
