package plugin_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/CarlosEduardoAD/chinchilla/chinchilla"
	"github.com/CarlosEduardoAD/chinchilla/plugin"
)

// pool stands in for pgxpool.Pool with the same lifecycle API:
// New(ctx, dsn) (*Pool, error), Ping, Acquire, Close.
// Real github.com/jackc/pgx/v5/pgxpool swaps in unchanged.
type pool struct {
	dsn    string
	closed atomic.Bool
}

func newPool(_ context.Context, dsn string) (*pool, error) {
	if dsn == "" {
		return nil, errors.New("pool: empty dsn")
	}
	return &pool{dsn: dsn}, nil
}

func (p *pool) Ping() error {
	if p.closed.Load() {
		return errors.New("pool: closed")
	}
	return nil
}

func (p *pool) Acquire() (string, error) { // fake conn
	if p.closed.Load() {
		return "", errors.New("pool: closed")
	}
	return "conn:" + p.dsn, nil
}

func (p *pool) Close() error { // pgxpool.Close has no error; keep it testable
	p.closed.Store(true)
	return nil
}

// New mirrors the plugin-constructor pattern: setup fn, inject middleware,
// cleanup fn — all stdlib, no framework coupling.
func New(ctx context.Context, dsn string) (plugin.Plugin, func(context.Context) error, *pool, error) {
	p, err := newPool(ctx, dsn)
	if err != nil {
		return nil, nil, nil, err
	}
	inject := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), poolKey, p)))
		})
	}
	cleanup := func(context.Context) error { return p.Close() }
	return inject, cleanup, p, nil
}

var poolKey = struct{}{}

func ctxPool(r *http.Request) *pool {
	return r.Context().Value(poolKey).(*pool)
}

// The hypothesis: a resource-owning plugin works with only the plain
// middleware signature plus OnShutdown for lifecycle. No plugin interface,
// no Mount/Unmount.
func TestPgxPluginLifecycle(t *testing.T) {
	m := chinchilla.New()
	inject, cleanup, p, err := New(context.Background(), "postgres://local")
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	m.Use(inject)
	m.OnShutdown(cleanup)

	// In-request access works via context.
	var gotConn string
	m.Get("/q", func(w http.ResponseWriter, r *http.Request) {
		conn, err := ctxPool(r).Acquire()
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		gotConn = conn
	})
	w := httptest.NewRecorder()
	m.ServeHTTP(w, httptest.NewRequest("GET", "/q", nil))
	if w.Code != 200 || gotConn != "conn:postgres://local" {
		t.Fatalf("handler: code=%d conn=%q", w.Code, gotConn)
	}
	if err := p.Ping(); err != nil {
		t.Fatalf("Ping before shutdown: %v", err)
	}

	// Shutdown closes the pool via the registered cleanup fn.
	if err := m.Shutdown(time.Second); err != http.ErrServerClosed {
		t.Fatalf("Shutdown = %v, want http.ErrServerClosed", err)
	}
	if !p.closed.Load() {
		t.Fatal("pool not closed after Shutdown")
	}
	if err := p.Ping(); err == nil {
		t.Fatal("Ping after shutdown succeeded, want error")
	}
}

func TestShutdownRunsAllFnsAndReturnsFirstError(t *testing.T) {
	m := chinchilla.New()
	var ran int64
	m.OnShutdown(func(context.Context) error { atomic.AddInt64(&ran, 1); return nil })
	m.OnShutdown(func(context.Context) error { atomic.AddInt64(&ran, 1); return errors.New("boom") })
	m.OnShutdown(func(context.Context) error { atomic.AddInt64(&ran, 1); return nil })

	err := m.Shutdown(time.Second)
	if err == nil || err.Error() != "boom" {
		t.Fatalf("Shutdown err = %v, want boom", err)
	}
	if got := atomic.LoadInt64(&ran); got != 3 {
		t.Fatalf("ran = %d, want 3 (all fns run despite error)", got)
	}

	// Second call is a no-op.
	if err := m.Shutdown(time.Second); err != http.ErrServerClosed {
		t.Fatalf("second Shutdown = %v, want http.ErrServerClosed", err)
	}
	if got := atomic.LoadInt64(&ran); got != 3 {
		t.Fatalf("ran after second Shutdown = %d, want 3", got)
	}
}

func TestConstructorPropagatesError(t *testing.T) {
	if _, _, _, err := New(context.Background(), ""); err == nil {
		t.Fatal("New with empty dsn succeeded, want error")
	}
}
