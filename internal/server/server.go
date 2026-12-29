package server

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/Eqziz/assignment2/internal/model"
	"github.com/Eqziz/assignment2/internal/store"
)

// Server serves the key-value HTTP API and tracks request statistics.
type Server struct {
	store     *store.Store[string, string]
	requests  atomic.Int64
	startTime time.Time
	handler   http.Handler
}

// New constructs a Server backed by the provided string-to-string Store.
func New(st *store.Store[string, string]) *Server {
	s := &Server{
		store:     st,
		startTime: time.Now(),
	}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /data", s.handlePostData)
	mux.HandleFunc("GET /data", s.handleGetAllData)
	mux.HandleFunc("GET /data/{key}", s.handleGetDataByKey)
	mux.HandleFunc("DELETE /data/{key}", s.handleDeleteData)
	mux.HandleFunc("GET /stats", s.handleStats)

	s.handler = s.countRequests(mux)
	return s
}

// Handler returns the root http.Handler wrapped with request counting middleware.
func (s *Server) Handler() http.Handler {
	return s.handler
}

// Requests returns the total number of HTTP requests handled so far.
func (s *Server) Requests() int64 {
	return s.requests.Load()
}

func (s *Server) countRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.requests.Add(1)
		next.ServeHTTP(w, r)
	})
}

func (s *Server) writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("failed to encode JSON response: %v", err)
	}
}

func (s *Server) handlePostData(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	var item model.Item
	if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
		s.writeJSON(w, http.StatusBadRequest, model.ErrorResponse{
			Error: "invalid JSON body",
		})
		return
	}

	if item.Key == "" || item.Value == "" {
		s.writeJSON(w, http.StatusBadRequest, model.ErrorResponse{
			Error: "key and value are required",
		})
		return
	}

	s.store.Set(item.Key, item.Value)
	s.writeJSON(w, http.StatusCreated, item)
}

func (s *Server) handleGetAllData(w http.ResponseWriter, _ *http.Request) {
	s.writeJSON(w, http.StatusOK, s.store.Snapshot())
}

func (s *Server) handleGetDataByKey(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")
	val, ok := s.store.Get(key)
	if !ok {
		s.writeJSON(w, http.StatusNotFound, model.ErrorResponse{
			Error: fmt.Sprintf("key %s not found", key),
		})
		return
	}
	s.writeJSON(w, http.StatusOK, model.Item{
		Key:   key,
		Value: val,
	})
}

func (s *Server) handleDeleteData(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")
	if !s.store.Delete(key) {
		s.writeJSON(w, http.StatusNotFound, model.ErrorResponse{
			Error: fmt.Sprintf("key %s not found", key),
		})
		return
	}
	s.writeJSON(w, http.StatusOK, model.DeleteResponse{
		Deleted: key,
	})
}

func (s *Server) handleStats(w http.ResponseWriter, _ *http.Request) {
	s.writeJSON(w, http.StatusOK, model.StatsResponse{
		Requests:      s.Requests(),
		Keys:          len(s.store.Snapshot()),
		UptimeSeconds: int64(time.Since(s.startTime).Seconds()),
	})
}
