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
		result := httpsnoop.CaptureMetrics(next, w, r)
		logger.Info(r.Context(), "http request completed", "method", r.Method,
			"route", strings.TrimPrefix(r.Pattern, r.Method+" "), "status_code", result.Code,
			"duration_ms", float64(result.Duration)/float64(time.Millisecond))
	}
}
