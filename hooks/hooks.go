// Package hooks provides composable, removable per-request hooks for
// http.Handler chains. Hooks are plain functions registered in a
// concurrency-safe registry; unregistering a hook fully removes it.
package hooks

import (
	"net/http"
	"reflect"
	"sync"
)

// Hook receives the outcome of a completed request.
//
// status is the HTTP status code written to the response (http.StatusOK
// if the handler never wrote one). err is the error returned by the
// handler chain, or nil. Hooks must not modify r.
type Hook func(r *http.Request, status int, err error)

// Hooks is a concurrency-safe registry of per-request hooks.
// Hooks fire in registration order.
type Hooks struct {
	mu    sync.RWMutex
	hooks []Hook
}

// New returns an empty hook registry.
func New() *Hooks { return &Hooks{} }

// Add registers fn. Duplicate registrations fire multiple times.
func (h *Hooks) Add(fn Hook) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.hooks = append(h.hooks, fn)
}

// Remove unregisters fn, removing only the first matching registration.
// It reports whether a registration was removed. After removal the hook
// can never fire again, including for in-flight requests that have not
// yet reached dispatch.
func (h *Hooks) Remove(fn Hook) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	for i, candidate := range h.hooks {
		if sameFunc(candidate, fn) {
			h.hooks = append(h.hooks[:i], h.hooks[i+1:]...)
			return true
		}
	}
	return false
}

// Dispatch calls every registered hook in registration order.
// A nil receiver or empty registry is a no-op.
func (h *Hooks) Dispatch(r *http.Request, status int, err error) {
	if h == nil {
		return
	}
	h.mu.RLock()
	snapshot := make([]Hook, len(h.hooks))
	copy(snapshot, h.hooks)
	h.mu.RUnlock()

	for _, fn := range snapshot {
		fn(r, status, err)
	}
}

// Len reports the number of registered hooks.
func (h *Hooks) Len() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.hooks)
}

// sameFunc reports whether two Hook values refer to the same function
// code pointer. Function values are not comparable with ==, so compare
// their underlying code pointers via reflection.
func sameFunc(a, b Hook) bool {
	va := reflect.ValueOf(a)
	vb := reflect.ValueOf(b)
	return va.IsValid() && vb.IsValid() &&
		va.Pointer() == vb.Pointer()
}
