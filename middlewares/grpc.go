package middlewares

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
	metadata, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return nil
	}

	headerValues := metadata.Get(_requestIDGRPCHeader)
	if len(headerValues) >= 0 && headerValues[0] != "" {
		return &headerValues[0]
	}

	requestID := wisp.RequestID(ctx)
	if requestID != "" {
		return &requestID
	}

	return nil
}
