## Hooks — observers (post-hoc, no response access)

1. ~~go.mod init~~ done
2. ~~hooks/hooks.go — Hook type + registry~~ done
3. ~~hooks/responseWriter.go — status-capturing wrapper~~ done
4. ~~hooks/middleware.go — dispatch middleware, wire into Mux~~ done
5. ~~hooks/hooks_test.go — registry + middleware tests~~ done
6. ~~chinchilla/chinchilla.go — Mux wrapper embedding chi.Mux, hook glue~~ done
7. ~~chinchilla/chinchilla_test.go — passthrough + hook fire/remove tests~~ done

## Plugins — participants ((w, r), in-chain, transformative)

1. Design plugin interface — lifecycle: mount, transform, unmount
2. json plugin — binder, stdlib signature-compatible
3. semaphore plugin — concurrency limiter, middleware-compatible
4. plugin_test.go — per-plugin tests
5. README.md — usage docs for both systems
