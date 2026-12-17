// Package plugin defines request-stage components ("plugins") that can
// interact with code execution and transform the response.
//
// A plugin is just a plain [http.Handler] middleware: its signature is
// identical to chi middleware, so it composes with [github.com/go-chi/chi/v5]
// and the standard library with no new concepts:
//
//	type Plugin func(http.Handler) http.Handler
//
// Mount a plugin anywhere a middleware fits — globally, per-route, or
// inline in a handler chain:
//
//	m := chinchilla.New()
//	m.Use(semaphore.Limit(10))       // whole router
//	m.With(json.New...).Post("/x", h) // per-route
//
// Bundled plugins are thin wrappers over the standard library so they can
// be removed by deleting the import and inserting another lib (e.g.
// encoding/json directly, or a third-party binder).
package plugin

import "net/http"

// Plugin is a composable request-stage component. It wraps a handler and
// may transform the request or the response. Signature-compatible with
// chi middleware and http.Handler chains.
type Plugin = func(next http.Handler) http.Handler
