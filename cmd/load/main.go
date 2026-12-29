package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"github.com/Eqziz/assignment2/internal/model"
)

const (
	baseURL           = "http://localhost:8080"
	workers           = 50
	requestsPerWorker = 20
)

func main() {
	client := &http.Client{
		Timeout: 10 * time.Second,
		Transport: &http.Transport{
			MaxIdleConns:        100,
			MaxIdleConnsPerHost: 100,
		},
	}

	var (
		wg        sync.WaitGroup
		sent      atomic.Int64
		succeeded atomic.Int64
		failed    atomic.Int64
		firstErr  atomic.Value
	)

	start := time.Now()
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			for i := 0; i < requestsPerWorker; i++ {
				payload := model.Item{
					Key:   fmt.Sprintf("w%02d-k%02d", workerID, i),
					Value: fmt.Sprintf("v-%02d-%02d", workerID, i),
				}
				body, err := json.Marshal(payload)
				if err != nil {
					failed.Add(1)
					firstErr.CompareAndSwap(nil, err.Error())
					continue
				}

				sent.Add(1)
				resp, err := client.Post(baseURL+"/data", "application/json", bytes.NewReader(body))
				if err != nil {
					failed.Add(1)
					firstErr.CompareAndSwap(nil, err.Error())
					continue
				}
				_, _ = io.Copy(io.Discard, resp.Body)
				resp.Body.Close()

				if resp.StatusCode == http.StatusCreated {
					succeeded.Add(1)
				} else {
					failed.Add(1)
					firstErr.CompareAndSwap(nil, fmt.Sprintf("unexpected status %d", resp.StatusCode))
				}
			}
		}(w)
	}

	wg.Wait()
	elapsed := time.Since(start)

	fmt.Printf("Load finished in %s\n", elapsed.Round(time.Millisecond))
	fmt.Printf("POST requests sent: %d (succeeded: %d, failed: %d)\n", sent.Load(), succeeded.Load(), failed.Load())
	if errMsg, ok := firstErr.Load().(string); ok {
		fmt.Printf("First error: %s\n", errMsg)
	}

	resp, err := client.Get(baseURL + "/stats")
	if err != nil {
		fmt.Printf("Failed to fetch GET /stats: %v\n", err)
		os.Exit(1)
	}
	defer resp.Body.Close()

	var stats model.StatsResponse
	if err := json.NewDecoder(resp.Body).Decode(&stats); err != nil {
		fmt.Printf("Failed to decode GET /stats response: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Total requests sent (including GET /stats): %d\n", sent.Load()+1)
	fmt.Printf("Server /stats reports: requests=%d, keys=%d, uptime_seconds=%d\n",
		stats.Requests, stats.Keys, stats.UptimeSeconds)
}
