package main

import (
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5/middleware"

	"github.com/CarlosEduardoAD/chinchilla/chinchilla"
	"github.com/CarlosEduardoAD/chinchilla/plugin/json"
	"github.com/CarlosEduardoAD/chinchilla/plugin/semaphore"
)

// Demonstrates plugins: request-stage components that can transform the
// request or response. A plugin is plain middleware —
// func(http.Handler) http.Handler — mounted anywhere a middleware fits.

// Todo is the resource exchanged as JSON.
type Todo struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
}

func main() {
	m := chinchilla.New()
	m.Use(middleware.Logger)
	m.Use(middleware.Recoverer)

	// Whole-router plugin: at most 2 concurrent requests, everything
	// beyond rejected immediately with 503 (no backlog).
	m.Use(semaphore.Limit(2, http.StatusServiceUnavailable))

	todos := []Todo{{ID: 1, Title: "write chinchilla examples"}}

	// GET: plugin json.Write encodes with application/json set for you,
	// failing before touching the response if v is not encodable.
	m.Get("/todos", func(w http.ResponseWriter, r *http.Request) {
		if err := json.Write(w, todos); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	})

	// POST: plugin json.Decode binds the body strictly
	// (DisallowUnknownFields), then json.Write echoes it back.
	m.Post("/todos", func(w http.ResponseWriter, r *http.Request) {
		var in Todo
		if err := json.Decode(r, &in); err != nil {
			http.Error(w, "bad json: "+err.Error(), http.StatusBadRequest)
			return
		}
		in.ID = len(todos) + 1
		todos = append(todos, in)
		if err := json.Write(w, in); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	})

	// Per-route plugin: only this endpoint is limited to 1 concurrent
	// request, rejected with the default 429.
	m.With(semaphore.Limit(1)).Get("/slow", func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(500 * time.Millisecond) // hold the token so concurrency is observable
		w.Write([]byte("only one at a time"))
	})

	// Streaming encode with the stdlib-compatible Encoder type.
	m.Get("/stream", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		enc := json.NewEncoder(w)
		enc.Encode(Todo{ID: 0, Title: "streamed"})
	})

	log.Println("plugins example on :3333 — try GET/POST /todos, /slow, /stream")
	log.Fatal(http.ListenAndServe(":3333", m))
}
