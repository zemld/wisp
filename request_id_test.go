package wisp_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/zemld/wisp"
)

func TestWithRequestID(t *testing.T) {
	tests := []struct {
		name      string
		ctx       context.Context
		requestID string
		want      string
		wantUUID  bool
	}{
		{
			name:      "stores provided id",
			ctx:       context.Background(),
			requestID: "abc",
			want:      "abc",
		},
		{
			name:      "generates uuid for empty string",
			ctx:       context.Background(),
			requestID: "",
			wantUUID:  true,
		},
		{
			name:      "overwrites existing id",
			ctx:       wisp.WithRequestID(context.Background(), "first"),
			requestID: "second",
			want:      "second",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := wisp.WithRequestID(tt.ctx, tt.requestID)
			got := wisp.RequestID(ctx)

			if tt.wantUUID {
				require.NotEmpty(t, got)
				_, err := uuid.Parse(got)
				require.NoError(t, err)
				return
			}

			require.Equal(t, tt.want, got)
		})
	}
}

func TestRequestID(t *testing.T) {
	tests := []struct {
		name string
		ctx  context.Context
		want string
	}{
		{
			name: "returns empty when not set",
			ctx:  context.Background(),
			want: "",
		},
		{
			name: "returns stored id",
			ctx:  wisp.WithRequestID(context.Background(), "stored"),
			want: "stored",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, wisp.RequestID(tt.ctx))
		})
	}
}
