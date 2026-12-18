// Package chinchilla wraps the chi-compatible router with a built-in
// hooks system. It embeds [chi.Mux] and wires a dispatch middleware so
// registered hooks fire after every completed request.
package chinchilla

import (
	"context"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/CarlosEduardoAD/chinchilla/hooks"
)

// Mux is a router that embeds [chi.Mux] and dispatches registered
// hooks after each request. It satisfies the [chi.Router] interface.
type Mux struct {
	*chi.Mux

	hooks    *hooks.Hooks
	shutdown []func(context.Context) error
}

// New returns a Mux with hook dispatch installed as the outermost
// middleware, so hooks observe the final status written to the response,
// including requests that panic (hooks fire before the panic propagates).
func New() *Mux {
	h := hooks.New()
	m := &Mux{Mux: chi.NewMux(), hooks: h}
	m.Use(hooks.Middleware(h))
	return m
}

// AddHook registers fn; it fires after every completed request in
// registration order. Duplicate registrations fire multiple times.
func (m *Mux) AddHook(fn hooks.Hook) { m.hooks.Add(fn) }

// RemoveHook unregisters fn, removing only the first matching
// registration. It reports whether a registration was removed.
func (m *Mux) RemoveHook(fn hooks.Hook) bool { return m.hooks.Remove(fn) }

// Hooks exposes the underlying registry.
func (m *Mux) Hooks() *hooks.Hooks { return m.hooks }

// OnShutdown registers fn to run when [Mux.Shutdown] is called, in
// registration order. This is the lifecycle escape hatch for plugins that
// own resources (connection pools, caches, file handles): the plugin
// constructor returns its middleware plus a cleanup fn, and the caller
// wires both explicitly:
//
//	inject, cleanup, err := pgxplugin.New(ctx, dsn)
//	if err != nil { ... }
//	m.Use(inject)
//	m.OnShutdown(cleanup)
//
// The framework never inspects resources; it only invokes fns at shutdown.
func (m *Mux) OnShutdown(fn func(context.Context) error) {
	m.shutdown = append(m.shutdown, fn)
}

// Shutdown runs registered shutdown fns in registration order with the
// given timeout, waiting up to timeout for each. It always runs every fn,
// even if one errors, and returns the first error. Safe to call once;
// subsequent calls return [http.ErrServerClosed].
func (m *Mux) Shutdown(timeout time.Duration) error {
	if len(m.shutdown) == 0 {
		return http.ErrServerClosed
	}
	fns := m.shutdown
	m.shutdown = nil // once-only

	var firstErr error
	for _, fn := range fns {
		ctx, cancel := context.WithTimeout(context.Background(), timeout)
		err := fn(ctx)
		cancel()
		if err != nil && firstErr == nil {
			firstErr = err
		}
	}
	if firstErr != nil {
		return firstErr
	}
	return http.ErrServerClosed
}
