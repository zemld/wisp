package client

import (
	"context"

	"github.com/google/uuid"
	"github.com/zemld/wisp"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

const _requestIDGRPCHeader = "x-request-id"

func (t *Trace) Intercept(ctx context.Context, method string, req, reply any, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
	return invoker(enrichContextWithRequestIDIfNeeded(ctx, getGRPCRequestID(ctx)), method, req, reply, cc, opts...)
}

func getGRPCRequestID(ctx context.Context) string {
	requestIDFromContext := wisp.RequestID(ctx)
	if requestIDFromContext != "" {
		return requestIDFromContext
	}

	requestID := getGRPCRequestIDFromMetadata(ctx)
	if requestID != nil {
		return *requestID
	}

	newRequestID := uuid.NewString()
	return newRequestID
}

func getGRPCRequestIDFromMetadata(ctx context.Context) *string {
	md, ok := metadata.FromOutgoingContext(ctx)
	if !ok {
		return nil
	}

	requestIDHeader := md.Get(_requestIDGRPCHeader)
	if len(requestIDHeader) == 0 {
		return nil
	}

	requestIDFromHeader := requestIDHeader[0]
	if requestIDFromHeader == "" {
		return nil
	}

	return &requestIDFromHeader
}

func enrichContextWithRequestIDIfNeeded(ctx context.Context, requestID string) context.Context {
	md, _ := metadata.FromOutgoingContext(ctx)
	if md == nil {
		md = metadata.MD{}
	}
	md.Set(_requestIDGRPCHeader, requestID)

	if wisp.RequestID(ctx) == "" {
		ctx = wisp.WithRequestID(ctx, requestID)
	}

	return metadata.NewOutgoingContext(ctx, md)
}
