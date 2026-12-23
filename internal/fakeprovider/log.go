package fakeprovider

import (
	"log/slog"
	"net/http"
)

// LogRequests wraps h to write one log line per request (D29, D53): "fake
// request" with the method, the path and the status, so that the manual tests
// can count requests. It never logs headers, the query or bodies.
func LogRequests(h http.Handler, logger *slog.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sw := &statusWriter{ResponseWriter: w, status: http.StatusOK}
		h.ServeHTTP(sw, r)
		logger.Info("fake request", "method", r.Method, "path", r.URL.Path, "status", sw.status)
	})
}

// statusWriter records the status of a response; 200 if the handler wrote
// nothing, as net/http does.
type statusWriter struct {
	http.ResponseWriter
	status int
	wrote  bool
}

func (s *statusWriter) WriteHeader(code int) {
	if !s.wrote {
		s.status, s.wrote = code, true
	}
	s.ResponseWriter.WriteHeader(code)
}

func (s *statusWriter) Write(b []byte) (int, error) {
	s.wrote = true
	return s.ResponseWriter.Write(b)
}

func (s *statusWriter) Unwrap() http.ResponseWriter { return s.ResponseWriter }
