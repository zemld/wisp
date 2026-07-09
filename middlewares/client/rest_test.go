package client

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/zemld/wisp"
)

type recordingRoundTripper struct {
	request  *http.Request
	response *http.Response
	err      error
}

func (rt *recordingRoundTripper) RoundTrip(r *http.Request) (*http.Response, error) {
	rt.request = r
	return rt.response, rt.err
}

func TestRequestIDMiddleware_RoundTrip(t *testing.T) {
	response := &http.Response{StatusCode: http.StatusOK}

	tests := []struct {
		name       string
		setup      func() *http.Request
		wantHeader string
		wantCtx    string
		wantErr    error
	}{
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
			name: "context wins over header",
			setup: func() *http.Request {
				ctx := wisp.WithRequestID(context.Background(), "ctx-id")
				req := httptest.NewRequest(http.MethodGet, "http://example.com", nil).WithContext(ctx)
				req.Header.Set("X-Request-ID", "header-id")
				return req
			},
			wantHeader: "ctx-id",
			wantCtx:    "ctx-id",
		},
		{
			name: "empty header replaced by context id",
			setup: func() *http.Request {
				ctx := wisp.WithRequestID(context.Background(), "ctx-id")
				req := httptest.NewRequest(http.MethodGet, "http://example.com", nil).WithContext(ctx)
				req.Header.Set("X-Request-ID", "")
				return req
			},
			wantHeader: "ctx-id",
			wantCtx:    "ctx-id",
		},
		{
			name: "generates id when missing",
			setup: func() *http.Request {
				return httptest.NewRequest(http.MethodGet, "http://example.com", nil)
			},
			wantHeader: "",
			wantCtx:    "",
		},
		{
			name: "empty header and context generates id",
			setup: func() *http.Request {
				req := httptest.NewRequest(http.MethodGet, "http://example.com", nil)
				req.Header.Set("X-Request-ID", "")
				return req
			},
			wantHeader: "",
			wantCtx:    "",
		},
		{
			name: "propagates round trip error",
			setup: func() *http.Request {
				return httptest.NewRequest(http.MethodGet, "http://example.com", nil)
			},
			wantErr: http.ErrHandlerTimeout,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			base := &recordingRoundTripper{
				response: response,
				err:      tt.wantErr,
			}
			mw := RequestIDMiddleware(base)

			req := tt.setup()
			originalHeader := req.Header.Get("X-Request-ID")

			gotResp, err := mw.RoundTrip(req)
			require.ErrorIs(t, err, tt.wantErr)

			if tt.wantErr != nil {
				return
			}

			require.Equal(t, response, gotResp)
			require.Equal(t, originalHeader, req.Header.Get("X-Request-ID"), "original request must not be mutated")

			if tt.wantHeader == "" && tt.wantCtx == "" {
				id := base.request.Header.Get("X-Request-ID")
				require.NotEmpty(t, id)
				_, parseErr := uuid.Parse(id)
				require.NoError(t, parseErr)
				require.Equal(t, id, wisp.RequestID(base.request.Context()))
			} else {
				require.Equal(t, tt.wantHeader, base.request.Header.Get("X-Request-ID"))
				require.Equal(t, tt.wantCtx, wisp.RequestID(base.request.Context()))
			}
		})
	}
}
