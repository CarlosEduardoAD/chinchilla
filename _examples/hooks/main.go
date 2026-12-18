package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"sync/atomic"
	"time"

	"github.com/CarlosEduardoAD/chinchilla/chinchilla"
)

// Demonstrates the hooks system: observers that fire after every
// completed request with the final status (and error, if any). Hooks
// are plain functions in a registry — they never touch the response.

// ctxKey distinguishes context values carried per-request.
type ctxKey int

const t0Key ctxKey = 1

func main() {
	m := chinchilla.New()

	// Audit log: every request, with outcome.
	m.AddHook(func(r *http.Request, status int, err error) {
		log.Printf("[audit] %s %s -> %d", r.Method, r.URL.Path, status)
	})

	// Metrics: simple error counter, removable at runtime.
	var errCount atomic.Int64
	errorCounter := func(r *http.Request, status int, err error) {
		if status >= 400 || err != nil {
			errCount.Add(1)
		}
	}
	m.AddHook(errorCounter)

	// Slow-request observer. Start time rides in the request context
	// via inline middleware; the hook only reads it.
	m.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			next.ServeHTTP(w, r.WithContext(
				context.WithValue(r.Context(), t0Key, time.Now())))
		})
	})
	m.AddHook(func(r *http.Request, status int, err error) {
		if t0, ok := r.Context().Value(t0Key).(time.Time); ok {
			if d := time.Since(t0); d > 50*time.Millisecond {
				log.Printf("[slow] %s %s took %s", r.Method, r.URL.Path, d)
			}
		}
	})

	m.Get("/ok", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("fine"))
	})
	m.Get("/error", func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "boom", http.StatusInternalServerError)
	})
	m.Get("/slow", func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(120 * time.Millisecond)
		w.Write([]byte("finally"))
	})

	// Removing a hook stops it firing entirely — even for requests
	// already in flight. Expose it via an admin endpoint here.
	m.Get("/admin/disable-metrics", func(w http.ResponseWriter, r *http.Request) {
		removed := m.RemoveHook(errorCounter)
		log.Printf("removed errorCounter: %v", removed)
		w.Write([]byte(http.StatusText(http.StatusOK)))
	})

	srv := &http.Server{Addr: ":3333", Handler: m}
	go func() {
		log.Println("hooks example on :3333 — try /ok, /error, /slow")
		if err := srv.ListenAndServe(); err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	srv.Shutdown(ctx)
	if err := m.Shutdown(5 * time.Second); err != nil && err != http.ErrServerClosed {
		log.Printf("shutdown hooks: %v", err)
	}
	log.Printf("total errors observed: %d", errCount.Load())
}
