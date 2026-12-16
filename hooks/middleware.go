package hooks

import (
	"fmt"
	"net/http"
)

// Middleware returns an http middleware that dispatches every registered
// hook after the handler chain completes. Hook panics propagate to the
// outer recoverer: if the handler panics, hooks are dispatched first with
// the panic value as err, then the panic is re-raised unchanged.
func Middleware(h *Hooks) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ww := NewResponseWriter(w)
			defer func() {
				if p := recover(); p != nil {
					var err error
					if e, ok := p.(error); ok {
						err = e
					} else {
						err = fmt.Errorf("panic: %v", p)
					}
					h.Dispatch(r, ww.Status(), err)
					panic(p)
				}
				h.Dispatch(r, ww.Status(), nil)
			}()
			next.ServeHTTP(ww, r)
		})
	}
}
