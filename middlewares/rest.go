package middlewares

import (
	"net/http"

	"github.com/google/uuid"
	"github.com/zemld/wisp"
)

const _requestIDHeader = "X-Request-ID"

func (t *Trace) Handle(next http.HandlerFunc) http.HandlerFunc {
	return Handle(next)
}

func Handle(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		requestID := getOrCreateRequestIDFromRequest(r)
		r = r.WithContext(wisp.WithRequestID(r.Context(), requestID))

		w.Header().Set(_requestIDHeader, requestID)
		next(w, r)
	}
}

func getOrCreateRequestIDFromRequest(r *http.Request) string {
	requestID := requestIDFromRequest(r)
	if requestID != nil {
		return *requestID
	}

	return uuid.NewString()
}

func requestIDFromRequest(r *http.Request) *string {
	requestID := r.Header.Get(_requestIDHeader)
	if requestID != "" {
		return &requestID
	}

	requestID = wisp.RequestID(r.Context())
	if requestID != "" {
		return &requestID
	}

	return nil
}
