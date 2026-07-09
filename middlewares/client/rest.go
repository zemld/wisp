package client

import (
	"net/http"

	"github.com/google/uuid"
	"github.com/zemld/wisp"
)

const _requestIDHeader = "X-Request-ID"

var _ http.RoundTripper = (*requestIDMiddleware)(nil)

func RequestIDMiddleware(next http.RoundTripper) http.RoundTripper {
	return &requestIDMiddleware{next: next}
}

type requestIDMiddleware struct {
	next http.RoundTripper
}

func (m *requestIDMiddleware) RoundTrip(r *http.Request) (*http.Response, error) {
	return m.next.RoundTrip(enrichRESTRequestWithIDIfNeeded(r, getRESTRequestID(r)))
}

func getRESTRequestID(r *http.Request) string {
	requestIDFromContext := wisp.RequestID(r.Context())
	if requestIDFromContext != "" {
		return requestIDFromContext
	}

	requestIDFromHeader := r.Header.Get(_requestIDHeader)
	if requestIDFromHeader != "" {
		return requestIDFromHeader
	}

	return uuid.NewString()
}

func enrichRESTRequestWithIDIfNeeded(r *http.Request, requestID string) *http.Request {
	ctx := r.Context()
	if requestIDFromContext := wisp.RequestID(ctx); requestIDFromContext == "" {
		ctx = wisp.WithRequestID(ctx, requestID)
	}

	req := r.Clone(ctx)
	req.Header.Set(_requestIDHeader, requestID)

	return req
}
