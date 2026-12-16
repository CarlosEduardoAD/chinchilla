// Package chinchilla wraps the chi-compatible router with a built-in
// hooks system. It embeds [chi.Mux] and wires a dispatch middleware so
// registered hooks fire after every completed request.
package chinchilla

import (
	"github.com/go-chi/chi/v5"

	"chinchilla/hooks"
)

// Mux is a router that embeds [chi.Mux] and dispatches registered
// hooks after each request. It satisfies the [chi.Router] interface.
type Mux struct {
	*chi.Mux

	hooks *hooks.Hooks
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
