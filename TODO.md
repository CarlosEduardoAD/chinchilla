## Hooks — observers (post-hoc, no response access)

1. ~~go.mod init~~ done
2. ~~hooks/hooks.go — Hook type + registry~~ done
3. ~~hooks/responseWriter.go — status-capturing wrapper~~ done
4. ~~hooks/middleware.go — dispatch middleware, wire into Mux~~ done
5. ~~hooks/hooks_test.go — registry + middleware tests~~ done
6. ~~chinchilla/chinchilla.go — Mux wrapper embedding chi.Mux, hook glue~~ done
7. ~~chinchilla/chinchilla_test.go — passthrough + hook fire/remove tests~~ done

## Plugins — participants ((w, r), in-chain, transformative)

1. ~~Design plugin interface~~ done — `Plugin = func(http.Handler) http.Handler`, mount anywhere middleware fits
2. ~~json plugin~~ done — `plugin/json/`, mirrors `encoding/json` API, swap lib = change import
3. ~~semaphore plugin~~ done — `plugin/semaphore/`, standalone type + `Limit` middleware, no backlog (use `middleware.Throttle` for that)
4. ~~plugin tests~~ done — `plugin/json/json_test.go`, `plugin/semaphore/semaphore_test.go`
5. ~~README.md — usage docs for both systems~~ done — `plugin/README.md` (hooks vs plugins table, json/semaphore usage, resource-owning pattern + OnShutdown, design principles)
