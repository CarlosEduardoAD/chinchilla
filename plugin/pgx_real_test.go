//go:build pgx_real

// Hypothesis test against the real pgx library. Requires a live Postgres:
//
//	PGX_TEST_DSN=postgres://user:pass@localhost/db go test -tags pgx_real ./plugin
package plugin_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/CarlosEduardoAD/chinchilla/chinchilla"
	"github.com/CarlosEduardoAD/chinchilla/plugin"
)

// NewPgx is the real-world pgx plugin constructor, exactly the pattern
// proven with the stand-in pool: setup fn, inject middleware, cleanup fn.
func NewPgx(ctx context.Context, dsn string) (plugin.Plugin, func(context.Context) error, *pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, nil, nil, err
	}
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, nil, nil, err
	}
	key := struct{}{}
	pgxKey = &key
	inject := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), pgxKey, pool)))
		})
	}
	cleanup := func(context.Context) error {
		pool.Close()
		return nil
	}
	return inject, cleanup, pool, nil
}

var pgxKey = &struct{}{}

func acquire(r *http.Request) (*pgxpool.Conn, error) {
	pool := r.Context().Value(pgxKey).(*pgxpool.Pool)
	return pool.Acquire(r.Context())
}

func TestRealPgxLifecycle(t *testing.T) {
	dsn := os.Getenv("PGX_TEST_DSN")
	if dsn == "" {
		t.Skip("PGX_TEST_DSN not set; skipping real-pgx test")
	}

	m := chinchilla.New()
	inject, cleanup, pool, err := NewPgx(context.Background(), dsn)
	if err != nil {
		t.Fatalf("NewPgx: %v", err)
	}
	m.Use(inject)
	m.OnShutdown(cleanup)

	var acquired bool
	m.Get("/q", func(w http.ResponseWriter, r *http.Request) {
		conn, err := acquire(r)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		defer conn.Release()
		var one int
		if err := conn.QueryRow(r.Context(), "SELECT 1").Scan(&one); err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		if one != 1 {
			t.Errorf("QueryRow = %d, want 1", one)
		}
		acquired = true
	})

	w := httptest.NewRecorder()
	m.ServeHTTP(w, httptest.NewRequest("GET", "/q", nil))
	if w.Code != 200 {
		t.Fatalf("handler: code=%d body=%s", w.Code, w.Body.String())
	}
	if !acquired {
		t.Fatal("handler did not run")
	}

	if err := m.Shutdown(time.Second); err != http.ErrServerClosed {
		t.Fatalf("Shutdown = %v, want http.ErrServerClosed", err)
	}
	// After Close, pool is closed: Acquire must fail.
	if _, err := pool.Acquire(context.Background()); err == nil {
		t.Fatal("pool.Acquire after Shutdown succeeded, want error")
	}
}

func TestRealPgxConstructorError(t *testing.T) {
	if _, _, _, err := NewPgx(context.Background(), "not a valid dsn"); err == nil {
		t.Fatal("NewPgx with invalid dsn succeeded, want error")
	}
}
