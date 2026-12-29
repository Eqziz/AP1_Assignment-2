package server

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/Eqziz/assignment2/internal/model"
	"github.com/Eqziz/assignment2/internal/store"
)

func newTestServer() *Server {
	return New(store.NewStore[string, string]())
}

func TestAPIEndpointsAndCounting(t *testing.T) {
	srv := newTestServer()
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	// 1. GET /data on empty store returns {}.
	resp, err := http.Get(ts.URL + "/data")
	if err != nil {
		t.Fatalf("GET /data failed: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	if ct := resp.Header.Get("Content-Type"); ct != "application/json" {
		t.Fatalf("expected application/json, got %q", ct)
	}
	var all map[string]string
	if err := json.NewDecoder(resp.Body).Decode(&all); err != nil {
		t.Fatalf("decode GET /data failed: %v", err)
	}
	if len(all) != 0 {
		t.Fatalf("expected empty map, got %v", all)
	}

	// 2. POST /data valid pair -> 201.
	resp, err = http.Post(ts.URL+"/data", "application/json", strings.NewReader(`{"key":"k1","value":"v1"}`))
	if err != nil {
		t.Fatalf("POST /data failed: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201, got %d", resp.StatusCode)
	}
	var item model.Item
	if err := json.NewDecoder(resp.Body).Decode(&item); err != nil {
		t.Fatalf("decode POST /data failed: %v", err)
	}
	if item.Key != "k1" || item.Value != "v1" {
		t.Fatalf("unexpected item: %+v", item)
	}

	// 3. POST /data invalid JSON -> 400.
	resp, err = http.Post(ts.URL+"/data", "application/json", strings.NewReader(`{invalid`))
	if err != nil {
		t.Fatalf("POST invalid json failed: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid JSON, got %d", resp.StatusCode)
	}

	// 4. POST /data missing value -> 400.
	resp, err = http.Post(ts.URL+"/data", "application/json", strings.NewReader(`{"key":"k2"}`))
	if err != nil {
		t.Fatalf("POST missing value failed: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 for missing value, got %d", resp.StatusCode)
	}

	// 5. POST /data empty key -> 400.
	resp, err = http.Post(ts.URL+"/data", "application/json", strings.NewReader(`{"key":"","value":"v2"}`))
	if err != nil {
		t.Fatalf("POST empty key failed: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 for empty key, got %d", resp.StatusCode)
	}

	// 6. GET /data/{key} existing -> 200.
	resp, err = http.Get(ts.URL + "/data/k1")
	if err != nil {
		t.Fatalf("GET /data/k1 failed: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	var fetched model.Item
	if err := json.NewDecoder(resp.Body).Decode(&fetched); err != nil {
		t.Fatalf("decode GET /data/k1 failed: %v", err)
	}
	if fetched.Key != "k1" || fetched.Value != "v1" {
		t.Fatalf("unexpected fetched item: %+v", fetched)
	}

	// 7. GET /data/{key} missing -> 404.
	resp, err = http.Get(ts.URL + "/data/missing")
	if err != nil {
		t.Fatalf("GET /data/missing failed: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", resp.StatusCode)
	}

	// 8. PUT /data wrong method -> 405.
	req, _ := http.NewRequest(http.MethodPut, ts.URL+"/data", nil)
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("PUT /data failed: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405, got %d", resp.StatusCode)
	}

	// 9. GET /unknown -> 404.
	resp, err = http.Get(ts.URL + "/unknown")
	if err != nil {
		t.Fatalf("GET /unknown failed: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404 for unknown path, got %d", resp.StatusCode)
	}

	// 10. DELETE /data/{key} existing -> 200.
	req, _ = http.NewRequest(http.MethodDelete, ts.URL+"/data/k1", nil)
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("DELETE /data/k1 failed: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 on delete, got %d", resp.StatusCode)
	}
	var del model.DeleteResponse
	if err := json.NewDecoder(resp.Body).Decode(&del); err != nil {
		t.Fatalf("decode DELETE response failed: %v", err)
	}
	if del.Deleted != "k1" {
		t.Fatalf("expected deleted=k1, got %q", del.Deleted)
	}

	// 11. DELETE /data/{key} missing -> 404.
	req, _ = http.NewRequest(http.MethodDelete, ts.URL+"/data/k1", nil)
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("second DELETE /data/k1 failed: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404 on second delete, got %d", resp.StatusCode)
	}

	// 12. GET /stats includes all prior 11 requests plus itself = 12, and 0 keys.
	resp, err = http.Get(ts.URL + "/stats")
	if err != nil {
		t.Fatalf("GET /stats failed: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 on stats, got %d", resp.StatusCode)
	}
	var stats model.StatsResponse
	if err := json.NewDecoder(resp.Body).Decode(&stats); err != nil {
		t.Fatalf("decode stats failed: %v", err)
	}
	if stats.Requests != 12 {
		t.Fatalf("expected 12 counted requests (including 400/404/405), got %d", stats.Requests)
	}
	if stats.Keys != 0 {
		t.Fatalf("expected 0 keys, got %d", stats.Keys)
	}
}

func TestConcurrentRequests(t *testing.T) {
	srv := newTestServer()
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	const workers = 20
	const perWorker = 10
	var wg sync.WaitGroup

	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for i := 0; i < perWorker; i++ {
				body := []byte(fmt.Sprintf(`{"key":"w%d-k%d","value":"v%d"}`, id, i, i))
				resp, err := http.Post(ts.URL+"/data", "application/json", bytes.NewReader(body))
				if err != nil {
					t.Errorf("POST failed: %v", err)
					return
				}
				resp.Body.Close()
			}
		}(w)
	}
	wg.Wait()

	resp, err := http.Get(ts.URL + "/stats")
	if err != nil {
		t.Fatalf("GET /stats failed: %v", err)
	}
	defer resp.Body.Close()
	var stats model.StatsResponse
	if err := json.NewDecoder(resp.Body).Decode(&stats); err != nil {
		t.Fatalf("decode stats failed: %v", err)
	}
	wantRequests := int64(workers*perWorker + 1)
	if stats.Requests != wantRequests {
		t.Fatalf("expected %d requests, got %d", wantRequests, stats.Requests)
	}
	if stats.Keys != workers*perWorker {
		t.Fatalf("expected %d keys, got %d", workers*perWorker, stats.Keys)
	}
}
