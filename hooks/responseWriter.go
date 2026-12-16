package hooks

import "net/http"

// ResponseWriter wraps http.ResponseWriter and records the status code
// written to the response, for use by hook dispatch.
type ResponseWriter struct {
	http.ResponseWriter
	status int
	wrote  bool
}

// NewResponseWriter wraps w.
func NewResponseWriter(w http.ResponseWriter) *ResponseWriter {
	return &ResponseWriter{ResponseWriter: w}
}

// WriteHeader records the status code and forwards the call.
// Only the first call sets the recorded status, matching net/http
// semantics for superfluous WriteHeader calls.
func (w *ResponseWriter) WriteHeader(status int) {
	if !w.wrote {
		w.status = status
		w.wrote = true
	}
	w.ResponseWriter.WriteHeader(status)
}

// Write forwards the write, implicitly recording http.StatusOK if no
// status was written yet, matching net/http semantics.
func (w *ResponseWriter) Write(b []byte) (int, error) {
	if !w.wrote {
		w.status = http.StatusOK
		w.wrote = true
	}
	return w.ResponseWriter.Write(b)
}

// Status returns the recorded status code. Before any write it reports
// http.StatusOK, the status net/http would send on handler return.
func (w *ResponseWriter) Status() int {
	if !w.wrote {
		return http.StatusOK
	}
	return w.status
}

// Written reports whether a status has been recorded.
func (w *ResponseWriter) Written() bool {
	return w.wrote
}
