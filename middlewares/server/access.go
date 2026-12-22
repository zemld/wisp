package server

import (
	"net/http"
	"strings"
	"time"

	"github.com/felixge/httpsnoop"
	"github.com/zemld/wisp"
)

// AccessLog logs completed requests using the matched route, never the raw URL.
// Wrap it with Handle to include the request ID.
func AccessLog(logger wisp.Logger, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		status := 0
		writer := httpsnoop.Wrap(w, httpsnoop.Hooks{
			WriteHeader: func(write httpsnoop.WriteHeaderFunc) httpsnoop.WriteHeaderFunc {
				return func(code int) {
					if status == 0 && (code == http.StatusSwitchingProtocols || code >= http.StatusOK) {
						status = code
					}
					write(code)
				}
			},
			Write: func(write httpsnoop.WriteFunc) httpsnoop.WriteFunc {
				return func(data []byte) (int, error) {
					if status == 0 {
						status = http.StatusOK
					}
					return write(data)
				}
			},
		})
		next(writer, r)
		if status == 0 {
			status = http.StatusOK
		}
		logger.Info(r.Context(), "http request completed", "method", r.Method,
			"route", strings.TrimPrefix(r.Pattern, r.Method+" "), "status_code", status,
			"duration_ms", float64(time.Since(start))/float64(time.Millisecond))
	}
}
