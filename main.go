package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Eqziz/assignment2/internal/server"
	"github.com/Eqziz/assignment2/internal/store"
	"github.com/Eqziz/assignment2/internal/worker"
)

func main() {
	kvStore := store.NewStore[string, string]()
	srv := server.New(kvStore)

	statsWorker := worker.New(5*time.Second, func() (int64, int) {
		return srv.Requests(), len(kvStore.Snapshot())
	})
	statsWorker.Start()

	httpSrv := &http.Server{
		Addr:              ":8080",
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	sigCtx, stopSignals := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stopSignals()

	serverErr := make(chan error, 1)
	go func() {
		log.Printf("server listening on %s", httpSrv.Addr)
		if err := httpSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErr <- err
			return
		}
		serverErr <- nil
	}()

	select {
	case err := <-serverErr:
		statsWorker.Stop()
		statsWorker.Wait()
		if err != nil {
			log.Printf("server failed: %v", err)
			os.Exit(1)
		}
		return
	case <-sigCtx.Done():
		log.Println("shutdown signal received, stopping worker and HTTP server")
	}

	statsWorker.Stop()
	statsWorker.Wait()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := httpSrv.Shutdown(shutdownCtx); err != nil {
		log.Printf("http server shutdown error: %v", err)
	}

	if err := <-serverErr; err != nil {
		log.Printf("http server error: %v", err)
		os.Exit(1)
	}

	log.Println("server shut down gracefully")
}
