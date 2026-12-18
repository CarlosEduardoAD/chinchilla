// Package semaphore is a plugin limiting the number of in-flight requests.
// It is an example plugin: plain middleware usable anywhere in the
// framework (globally, per-route, or inline), and its core type works
// standalone outside the HTTP chain.
package semaphore

import (
	"net/http"

	"github.com/CarlosEduardoAD/chinchilla/plugin"
)

// Semaphore holds up to n concurrent tokens.
type Semaphore struct {
	tokens chan struct{}
}

// New returns a Semaphore allowing n concurrent holders. Panics if n < 1.
func New(n int) *Semaphore {
	if n < 1 {
		panic("github.com/CarlosEduardoAD/chinchilla/plugin/semaphore: New expects n > 0")
	}
	return &Semaphore{tokens: make(chan struct{}, n)}
}

// TryAcquire takes a token without blocking. Reports success.
func (s *Semaphore) TryAcquire() bool {
	select {
	case s.tokens <- struct{}{}:
		return true
	default:
		return false
	}
}

// Release returns a token. Only call after a successful Acquire/TryAcquire.
func (s *Semaphore) Release() {
	select {
	case <-s.tokens:
	default:
	}
}

// Limit returns middleware that rejects requests beyond n concurrent
// in-flight ones with status (default 429 Too Many Requests). Requests
// that would block are rejected immediately — no backlog; use
// middleware.Throttle for that.
func Limit(n int, status ...int) plugin.Plugin {
	code := http.StatusTooManyRequests
	if len(status) > 0 {
		code = status[0]
	}
	s := New(n)
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !s.TryAcquire() {
				http.Error(w, http.StatusText(code), code)
				return
			}
			defer s.Release()
			next.ServeHTTP(w, r)
		})
	}
}
