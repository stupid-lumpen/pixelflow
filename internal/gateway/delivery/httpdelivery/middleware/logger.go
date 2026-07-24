package middleware

import (
	"log/slog"
	"net/http"
	"time"
)

type ResponseWriterDelegator struct {
	http.ResponseWriter
	statusCode int
	written    int64
}

func newResponseWriterDelegator(w http.ResponseWriter) *ResponseWriterDelegator {
	return &ResponseWriterDelegator{ResponseWriter: w, statusCode: http.StatusOK}
}

func (r *ResponseWriterDelegator) WriteHeader(statusCode int) {
	r.statusCode = statusCode
	r.ResponseWriter.WriteHeader(statusCode)
}

func (r *ResponseWriterDelegator) Write(buff []byte) (int, error) {
	n, err := r.ResponseWriter.Write(buff)
	r.written += int64(n)

	return n, err
}

func Logger(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()

			wrapped := newResponseWriterDelegator(w)

			next.ServeHTTP(wrapped, r)

			duration := time.Since(start)

			logger.Info(
				"HTTP Request",
				slog.String("method", r.Method),
				slog.String("path", r.URL.Path),
				slog.Int("status", wrapped.statusCode),
				slog.Int64("bytes", wrapped.written),
				slog.Duration("duration", duration),
				slog.String("remote_addr", r.RemoteAddr),
				slog.String("user_agent", r.UserAgent()),
			)
		})
	}
}
