package server

import (
	"net/http"
	"strings"
	"time"

	"github.com/zemld/wisp"
)

type AccessLogger struct {
	logger wisp.Logger
}

func NewAccessLog(logger wisp.Logger) *AccessLogger {
	return &AccessLogger{logger: logger}
}

func AccessLog(logger wisp.Logger, next http.HandlerFunc) http.HandlerFunc {
	return NewAccessLog(logger).Handle(next)
}

func (m *AccessLogger) Handle(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		writer := &responseWriter{ResponseWriter: w}

		next(writer, r)

		m.logger.Info(r.Context(), "http request completed",
			"method", r.Method,
			"route", strings.TrimPrefix(r.Pattern, r.Method+" "),
			"status_code", writer.statusCode(),
			"duration_ms", float64(time.Since(start))/float64(time.Millisecond),
		)
	}
}
