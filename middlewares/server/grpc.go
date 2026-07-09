package server

import (
	"context"

	"github.com/google/uuid"
	"github.com/zemld/wisp"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

const _requestIDGRPCHeader = "x-request-id"

func (t *Trace) Intercept(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp any, err error) {
	ctx = wisp.WithRequestID(ctx, getOrCreateRequestID(ctx))

	return handler(ctx, req)
}

func getOrCreateRequestID(ctx context.Context) string {
	requestID := getRequestIDFromGRPCRequest(ctx)
	if requestID == nil {
		return uuid.NewString()
	}

	return *requestID
}

func getRequestIDFromGRPCRequest(ctx context.Context) *string {
	if md, ok := metadata.FromIncomingContext(ctx); ok {
		for _, v := range md.Get(_requestIDGRPCHeader) {
			if v != "" {
				id := v
				return &id
			}
		}
	}

	if requestID := wisp.RequestID(ctx); requestID != "" {
		return &requestID
	}

	return nil
}
