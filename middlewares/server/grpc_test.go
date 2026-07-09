package server

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"

	"github.com/zemld/wisp"
)

type recordingHandler struct {
	ctx  context.Context
	resp any
	err  error
}

func (h *recordingHandler) handler(ctx context.Context, req any) (any, error) {
	h.ctx = ctx
	return h.resp, h.err
}

func TestTrace_Intercept(t *testing.T) {
	trace := NewTrace()

	tests := []struct {
		name          string
		setup         func() context.Context
		wantRequestID string
		wantErr       error
	}{
		{
			name: "incoming metadata id used when no context",
			setup: func() context.Context {
				return metadata.NewIncomingContext(context.Background(), metadata.Pairs("x-request-id", "md-id"))
			},
			wantRequestID: "md-id",
		},
		{
			name: "context id used when no metadata",
			setup: func() context.Context {
				return wisp.WithRequestID(context.Background(), "ctx-id")
			},
			wantRequestID: "ctx-id",
		},
		{
			name: "both equal",
			setup: func() context.Context {
				ctx := wisp.WithRequestID(context.Background(), "same-id")
				return metadata.NewIncomingContext(ctx, metadata.Pairs("x-request-id", "same-id"))
			},
			wantRequestID: "same-id",
		},
		{
			name: "incoming metadata wins over context",
			setup: func() context.Context {
				ctx := wisp.WithRequestID(context.Background(), "ctx-id")
				return metadata.NewIncomingContext(ctx, metadata.Pairs("x-request-id", "md-id"))
			},
			wantRequestID: "md-id",
		},
		{
			name: "generates id when missing",
			setup: func() context.Context {
				return context.Background()
			},
			wantRequestID: "",
		},
		{
			name: "empty metadata value generates id",
			setup: func() context.Context {
				return metadata.NewIncomingContext(context.Background(), metadata.Pairs("x-request-id", ""))
			},
			wantRequestID: "",
		},
		{
			name: "first non-empty value used when multiple",
			setup: func() context.Context {
				return metadata.NewIncomingContext(context.Background(), metadata.Pairs("x-request-id", "", "x-request-id", "md-id"))
			},
			wantRequestID: "md-id",
		},
		{
			name: "propagates handler error",
			setup: func() context.Context {
				return context.Background()
			},
			wantErr: context.Canceled,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := &recordingHandler{resp: "ok", err: tt.wantErr}
			ctx := tt.setup()

			_, err := trace.Intercept(ctx, nil, &grpc.UnaryServerInfo{}, h.handler)
			require.ErrorIs(t, err, tt.wantErr)

			if tt.wantErr != nil {
				return
			}

			gotID := wisp.RequestID(h.ctx)
			if tt.wantRequestID == "" {
				require.NotEmpty(t, gotID)
				_, parseErr := uuid.Parse(gotID)
				require.NoError(t, parseErr)
			} else {
				require.Equal(t, tt.wantRequestID, gotID)
			}
		})
	}
}
