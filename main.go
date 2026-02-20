package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

type resp struct {
	OK       bool   `json:"ok"`
	Message  string `json:"message,omitempty"`
	HitID    int64  `json:"hit_id,omitempty"`
	HitCount int64  `json:"hit_count,omitempty"`
}

func main() {
	addr := env("HTTP_ADDR", ":8080")
	dbURL := env("DATABASE_URL", "postgres://app:app@127.0.0.1:5432/appdb?sslmode=disable")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	db, err := NewDB(ctx, dbURL)
	if err != nil {
		log.Fatalf("db init failed: %v", err)
	}
	defer db.Close()

	mux := http.NewServeMux()

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, resp{OK: true})
	})

	mux.HandleFunc("/dbping", func(w http.ResponseWriter, r *http.Request) {
		pctx, pcancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer pcancel()
		if err := db.Pool.Ping(pctx); err != nil {
			writeJSON(w, http.StatusServiceUnavailable, resp{OK: false, Message: err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, resp{OK: true})
	})

	// This is the “HTTP request => DB call” path.
	mux.HandleFunc("/hit", func(w http.ResponseWriter, r *http.Request) {
		ua := r.UserAgent()
		hctx, hcancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer hcancel()

		id, err := db.InsertHit(hctx, r.URL.Path, ua)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, resp{OK: false, Message: err.Error()})
			return
		}

		cnt, err := db.CountHits(hctx)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, resp{OK: false, Message: err.Error()})
			return
		}

		writeJSON(w, http.StatusOK, resp{OK: true, HitID: id, HitCount: cnt})
	})

	srv := &http.Server{
		Addr:              addr,
		Handler:           logRequests(mux),
		ReadHeaderTimeout: 5 * time.Second,
	}

	// Clean shutdown
	go func() {
		ch := make(chan os.Signal, 2)
		signal.Notify(ch, syscall.SIGINT, syscall.SIGTERM)
		<-ch
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(ctx)
	}()

	log.Printf("listening on %s", addr)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server error: %v", err)
	}
}

func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s %s", r.Method, r.URL.Path, time.Since(start))
	})
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("content-type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

