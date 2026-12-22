package server

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/zemld/wisp"
)

func TestAccessLog(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status int
	}{
		{"implicit success", 200},
		{"rejected", 403},
		{"protocol upgrade", http.StatusSwitchingProtocols},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			logger := wisp.NewLogger(slog.New(slog.NewJSONHandler(&buf, nil)))
			mux := http.NewServeMux()
			mux.HandleFunc("GET /items/{id}", func(w http.ResponseWriter, r *http.Request) {
				if tc.status != 200 {
					w.WriteHeader(tc.status)
				}
			})
			r := httptest.NewRequest("GET", "/items/private?ticket=secret", nil)
			r.Header.Set("X-Request-ID", "trace")
			Handle(AccessLog(logger, mux.ServeHTTP))(httptest.NewRecorder(), r)
			require.NotContains(t, buf.String(), "secret")
			var entry map[string]any
			require.NoError(t, json.Unmarshal(buf.Bytes(), &entry))
			require.Equal(t, "/items/{id}", entry["route"])
			require.Equal(t, "trace", entry["request_id"])
			require.EqualValues(t, tc.status, entry["status_code"])
			require.Contains(t, entry, "duration_ms")
		})
	}
}

func TestAccessLogHandle(t *testing.T) {
	for _, tc := range []struct {
		name   string
		handle http.HandlerFunc
		status int
	}{
		{"body commits status", func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write([]byte("ok"))
			w.WriteHeader(http.StatusBadRequest)
		}, http.StatusOK},
		{"flush commits status", func(w http.ResponseWriter, _ *http.Request) {
			w.(http.Flusher).Flush()
			w.WriteHeader(http.StatusBadRequest)
		}, http.StatusOK},
		{"early hints before rejection", func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusEarlyHints)
			w.WriteHeader(http.StatusForbidden)
		}, http.StatusForbidden},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			logger := wisp.NewLogger(slog.New(slog.NewJSONHandler(&buf, nil)))
			handler := NewAccessLog(logger).Handle(tc.handle)
			handler(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/", nil))
			var entry map[string]any
			require.NoError(t, json.Unmarshal(buf.Bytes(), &entry))
			require.EqualValues(t, tc.status, entry["status_code"])
		})
	}
}
