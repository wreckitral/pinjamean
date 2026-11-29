package logs

import (
	"context"
	"net/http"
	"os"
	"time"

	"github.com/go-chi/chi/v5/middleware"
	"github.com/google/uuid"
	"github.com/rs/zerolog"
)

func init() {
	zerolog.TimeFieldFormat = time.RFC3339
}

// defaultLogger writes JSON to stdout with a timestamp.
var defaultLogger = zerolog.New(os.Stdout).With().Timestamp().Logger()

// New creates a Zerolog logger configured for JSON output to stdout.
func New() zerolog.Logger {
	return zerolog.New(os.Stdout).With().Timestamp().Logger()
}

// FromContext extracts the zerolog.Logger from ctx.
// If the context does not contain a logger, it creates one guaranteed to have
// a request_id (retrieved from chi middleware or generated via UUID).
func FromContext(ctx context.Context) *zerolog.Logger {
	if ctx == nil {
		l := defaultLogger.With().Str("request_id", uuid.NewString()).Logger()
		return &l
	}

	logger := zerolog.Ctx(ctx)
	if logger == nil || logger.GetLevel() == zerolog.Disabled {
		reqID := middleware.GetReqID(ctx)
		if reqID == "" {
			reqID = uuid.NewString()
		}
		l := defaultLogger.With().Str("request_id", reqID).Logger()
		return &l
	}

	return logger
}

// WithRequestID injects request_id into a child logger and returns an updated context.
func WithRequestID(ctx context.Context, reqID string) (context.Context, zerolog.Logger) {
	if reqID == "" {
		reqID = uuid.NewString()
	}
	logger := defaultLogger.With().Str("request_id", reqID).Logger()
	return logger.WithContext(ctx), logger
}

// NewZerologMiddleware returns a Chi HTTP middleware that attaches a request_id
// to every log line, stores the logger in the request context, and logs HTTP requests
// and responses in structured JSON format.
func NewZerologMiddleware(logger zerolog.Logger) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			reqID := middleware.GetReqID(r.Context())
			if reqID == "" {
				reqID = uuid.NewString()
			}

			reqLogger := logger.With().Str("request_id", reqID).Logger()
			ctx := reqLogger.WithContext(r.Context())

			ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
			start := time.Now()

			reqLogger.Info().
				Str("http_method", r.Method).
				Str("uri", r.RequestURI).
				Str("remote_addr", r.RemoteAddr).
				Msg("Request started")

			defer func() {
				elapsed := time.Since(start)
				reqLogger.Info().
					Int("resp_status", ww.Status()).
					Int("resp_bytes_length", ww.BytesWritten()).
					Float64("resp_elapsed_ms", float64(elapsed.Microseconds())/1000.0).
					Msg("Request completed")
			}()

			next.ServeHTTP(ww, r.WithContext(ctx))
		})
	}
}
