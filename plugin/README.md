# Chinchilla: hooks & plugins

Chinchilla extends [chi](https://github.com/go-chi/chi) with two extension
systems, both strictly stdlib-compatible (`net/http` only, no third-party
dependencies):

| System | Signature | Access | Runs |
|---|---|---|---|
| [**Plugins**](#plugins) | `func(http.Handler) http.Handler` | `(w, r)`, in-chain, may transform the response | during the request |
| [**Hooks**](#hooks) | `func(*http.Request, int, error)` | post-hoc, **no response access** | after the request |

Both are plain function types — no registration machinery, no plugin
interface, nothing to remove except an import and a wiring line.

## Install

```sh
go get github.com/CarlosEduardoAD/chinchilla
```

## Quick start

```go
package main

import (
	"net/http"

	"github.com/CarlosEduardoAD/chinchilla/chinchilla"
	"github.com/CarlosEduardoAD/chinchilla/plugin/semaphore"
)

func main() {
	m := chinchilla.New()

	m.Use(semaphore.Limit(10)) // whole-router plugin

	m.Post("/jobs", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("queued"))
	})

	m.AddHook(func(r *http.Request, status int, err error) {
		// fires after every request, even on panic
	})

	http.ListenAndServe(":3000", m)
}
```

---

## Plugins

A plugin is a composable request-stage component:

```go
package plugin

type Plugin func(next http.Handler) http.Handler
```

The type alias keeps the signature identical to chi middleware and to any
`net/http` middleware in the ecosystem, so plugins compose with everything
you already have.

### Mounting

Anywhere a middleware fits:

```go
m := chinchilla.New()

m.Use(semaphore.Limit(10))        // whole router (runs early)
m.With(jsonDecoder).Post("/x", h) // inline in a group
m.Get("/y", jsonDecoder, h)       // per-route
```

### Bundled plugins

| Package | What it does |
|---|---|
| [`plugin/json`](json/) | `encoding/json` API as a binder — stdlib-signature-compatible |
| [`plugin/semaphore`](semaphore/) | in-flight request limiter, standalone type + middleware |

#### json

Every exported symbol mirrors `encoding/json` exactly (`Marshal`,
`Unmarshal`, `NewDecoder`, `NewEncoder`, `Decoder`, `Encoder`, `Valid`, ...),
so switching libraries later is an import-path change. A few extra helpers
that the stdlib does not have are provided on top (`MustMarshal`, `Write`,
`Decode`, `Read`):

```go
import json "github.com/CarlosEduardoAD/chinchilla/plugin/json"

func PostItem(w http.ResponseWriter, r *http.Request) {
	var item Item
	if err := json.Decode(r, &item); err != nil { // disallows unknown fields
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	// ... process item ...
	json.Write(w, item) // sets Content-Type: application/json
}
```

To migrate to another JSON lib, delete the import, insert the new one, and
replace the few helper calls — no framework coupling to undo.

#### semaphore

Caps in-flight requests. Full → immediate rejection (no backlog; use
`middleware.Throttle` when you want one):

```go
m.Use(semaphore.Limit(10))                          // 429 when full
m.Get("/export", semaphore.Limit(2, 503), handler)  // custom status
```

The core type also works standalone:

```go
s := semaphore.New(4)
if s.TryAcquire() { defer s.Release() }
```

### Resource-owning plugins (lifecycle)

Plugins that own resources — a database pool, a cache, a file handle — do
not need a special interface. Ship a constructor returning the middleware
plus a cleanup function, and the caller wires both:

```go
package pgxplugin

func New(ctx context.Context, dsn string) (plugin.Plugin, func(context.Context) error, error) {
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, nil, err
	}
	key := struct{}{}
	inject := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), &key, pool)))
		})
	}
	return inject, func(context.Context) error { pool.Close(); return nil }, nil
}
```

```go
inject, cleanup, err := pgxplugin.New(ctx, dsn)
if err != nil { log.Fatal(err) }
m.Use(inject)
m.OnShutdown(cleanup)

// handler side: pool lives in the request context
pool := r.Context().Value(&key).(*pgxpool.Pool)
```

The framework never inspects resources — it only invokes the cleanup
functions at shutdown. This pattern is proven against the real
`github.com/jackc/pgx/v5/pgxpool` (see `plugin/pgx_real_test.go`, run with
`-tags pgx_real` and a live Postgres).

### Writing your own

Any `func(http.Handler) http.Handler` is a plugin:

```go
func requestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r.WithContext(
			context.WithValue(r.Context(), key, uuid.NewString())))
	})
}
```

---

## Hooks

Hooks are observers, not participants. They fire **after** a request
completes and receive `(r *http.Request, status int, err error)`. They
cannot touch the response — that restriction is the point: observation
stays out of the request path.

```go
m.AddHook(func(r *http.Request, status int, err error) {
	log.Printf("%s %s -> %d (err: %v)", r.Method, r.URL.Path, status, err)
})

fn := func(r *http.Request, status int, err error) { ... }
m.AddHook(fn)
m.RemoveHook(fn) // removes the first matching registration
```

Hooks fire even on panics (the dispatch middleware is outermost, so the
captured status is the final one written to the response).

---

## Design principles

1. **stdlib based** — both systems are plain function types over
   `net/http`; no third-party dependencies.
2. **easy to use** — mount with `Use`, observe with `AddHook`, wire
   lifecycle with `OnShutdown`. No interfaces to satisfy.
3. **easy to remove** — every integration is a closure. Deleting a plugin
   means deleting its import and its wiring lines; nothing in the
   framework holds state about it.

For the hook internals, see [hooks/](../hooks/).
