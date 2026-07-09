package client

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"

	"github.com/zemld/wisp"
)

type recordingInvoker struct {
	ctx context.Context
	err error
}

func (i *recordingInvoker) invoker(ctx context.Context, method string, req, reply any, cc *grpc.ClientConn, opts ...grpc.CallOption) error {
	i.ctx = ctx
	return i.err
}

func outgoingRequestID(ctx context.Context) []string {
	md, _ := metadata.FromOutgoingContext(ctx)
	return md.Get("x-request-id")
}

func TestTrace_Intercept(t *testing.T) {
	trace := NewTrace()

	tests := []struct {
		name          string
		setup         func() context.Context
		wantRequestID string
		wantErr       error
		wantExtraKeys map[string][]string
	}{
		{
			name: "context id used when no outgoing metadata",
			setup: func() context.Context {
				return wisp.WithRequestID(context.Background(), "ctx-id")
			},
			wantRequestID: "ctx-id",
		},
		{
			name: "outgoing metadata id used when no context",
			setup: func() context.Context {
				return metadata.NewOutgoingContext(context.Background(), metadata.Pairs("x-request-id", "md-id"))
			},
			wantRequestID: "md-id",
		},
		{
			name: "both equal",
			setup: func() context.Context {
				ctx := wisp.WithRequestID(context.Background(), "same-id")
				return metadata.NewOutgoingContext(ctx, metadata.Pairs("x-request-id", "same-id"))
			},
			wantRequestID: "same-id",
		},
		{
			name: "context wins over outgoing metadata",
			setup: func() context.Context {
				ctx := wisp.WithRequestID(context.Background(), "ctx-id")
				return metadata.NewOutgoingContext(ctx, metadata.Pairs("x-request-id", "md-id"))
			},
			wantRequestID: "ctx-id",
		},
		{
			name: "generates id when missing",
			setup: func() context.Context {
				return context.Background()
			},
			wantRequestID: "",
		},
		{
			name: "empty metadata value replaced by generated id",
			setup: func() context.Context {
				return metadata.NewOutgoingContext(context.Background(), metadata.Pairs("x-request-id", ""))
			},
			wantRequestID: "",
		},
		{
			name: "empty metadata value replaced by context id",
			setup: func() context.Context {
				ctx := wisp.WithRequestID(context.Background(), "ctx-id")
				return metadata.NewOutgoingContext(ctx, metadata.Pairs("x-request-id", ""))
			},
			wantRequestID: "ctx-id",
		},
		{
			name: "preserves unrelated metadata keys",
			setup: func() context.Context {
				return metadata.NewOutgoingContext(context.Background(), metadata.Pairs("trace-id", "trace"))
			},
			wantRequestID: "",
			wantExtraKeys: map[string][]string{
				"trace-id": {"trace"},
			},
		},
		{
			name: "replaces multiple metadata values with context id",
			setup: func() context.Context {
				ctx := wisp.WithRequestID(context.Background(), "ctx-id")
				return metadata.NewOutgoingContext(ctx, metadata.Pairs("x-request-id", "md1", "x-request-id", "md2"))
			},
			wantRequestID: "ctx-id",
		},
		{
			name: "propagates invoker error",
			setup: func() context.Context {
				return wisp.WithRequestID(context.Background(), "ctx-id")
			},
			wantRequestID: "ctx-id",
			wantErr:       context.Canceled,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			inv := &recordingInvoker{err: tt.wantErr}
			ctx := tt.setup()

			err := trace.Intercept(ctx, "/svc/Method", nil, nil, nil, inv.invoker)
			require.ErrorIs(t, err, tt.wantErr)

			gotID := wisp.RequestID(inv.ctx)
			if tt.wantRequestID == "" && tt.wantErr == nil {
				require.NotEmpty(t, gotID)
				_, parseErr := uuid.Parse(gotID)
				require.NoError(t, parseErr)
				require.Equal(t, []string{gotID}, outgoingRequestID(inv.ctx))
			} else {
				require.Equal(t, tt.wantRequestID, gotID)
				require.Equal(t, []string{tt.wantRequestID}, outgoingRequestID(inv.ctx))
			}

			if tt.wantExtraKeys != nil {
				md, _ := metadata.FromOutgoingContext(inv.ctx)
				for key, vals := range tt.wantExtraKeys {
					require.Equal(t, vals, md.Get(key))
				}
			}
		})
	}
}
