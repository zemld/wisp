package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/zemld/wisp"
)

func TestHandle(t *testing.T) {
	tests := []struct {
		name       string
		setup      func() *http.Request
		wantHeader string
		wantCtx    string
	}{
		{
			name: "header id used when no context",
			setup: func() *http.Request {
				req := httptest.NewRequest(http.MethodGet, "http://example.com", nil)
				req.Header.Set("X-Request-ID", "header-id")
				return req
			},
			wantHeader: "header-id",
			wantCtx:    "header-id",
		},
		{
			name: "context id used when no header",
			setup: func() *http.Request {
				ctx := wisp.WithRequestID(context.Background(), "ctx-id")
				return httptest.NewRequest(http.MethodGet, "http://example.com", nil).WithContext(ctx)
			},
			wantHeader: "ctx-id",
			wantCtx:    "ctx-id",
		},
		{
			name: "both equal",
			setup: func() *http.Request {
				ctx := wisp.WithRequestID(context.Background(), "same-id")
				req := httptest.NewRequest(http.MethodGet, "http://example.com", nil).WithContext(ctx)
				req.Header.Set("X-Request-ID", "same-id")
				return req
			},
			wantHeader: "same-id",
			wantCtx:    "same-id",
		},
		{
			name: "header wins over context",
			setup: func() *http.Request {
				ctx := wisp.WithRequestID(context.Background(), "ctx-id")
				req := httptest.NewRequest(http.MethodGet, "http://example.com", nil).WithContext(ctx)
				req.Header.Set("X-Request-ID", "header-id")
				return req
			},
			wantHeader: "header-id",
			wantCtx:    "header-id",
		},
		{
			name: "empty header generates id",
			setup: func() *http.Request {
				req := httptest.NewRequest(http.MethodGet, "http://example.com", nil)
				req.Header.Set("X-Request-ID", "")
				return req
			},
			wantHeader: "",
			wantCtx:    "",
		},
		{
			name: "generates id when missing",
			setup: func() *http.Request {
				return httptest.NewRequest(http.MethodGet, "http://example.com", nil)
			},
			wantHeader: "",
			wantCtx:    "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var handlerCtx context.Context
			h := Handle(func(w http.ResponseWriter, r *http.Request) {
				handlerCtx = r.Context()
			})

			req := tt.setup()
			rec := httptest.NewRecorder()

			h(rec, req)

			if tt.wantHeader == "" && tt.wantCtx == "" {
				id := rec.Header().Get("X-Request-ID")
				require.NotEmpty(t, id)
				_, parseErr := uuid.Parse(id)
				require.NoError(t, parseErr)
				require.Equal(t, id, wisp.RequestID(handlerCtx))
			} else {
				require.Equal(t, tt.wantHeader, rec.Header().Get("X-Request-ID"))
				require.Equal(t, tt.wantCtx, wisp.RequestID(handlerCtx))
			}
		})
	}
}
