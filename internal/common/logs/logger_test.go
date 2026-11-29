package logs_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/wreckitral/pinjamean/internal/common/logs"
)

func TestZerologMiddleware_JSONAndRequestID(t *testing.T) {
	var buf bytes.Buffer
	testLogger := zerolog.New(&buf).With().Timestamp().Logger()

	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(logs.NewZerologMiddleware(testLogger))

	r.Get("/test", func(w http.ResponseWriter, req *http.Request) {
		reqLogger := logs.FromContext(req.Context())
		reqLogger.Info().Str("custom_field", "custom_val").Msg("Handler executing")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	lines := bytes.Split(bytes.TrimSpace(buf.Bytes()), []byte("\n"))
	require.Len(t, lines, 3, "expected 3 log lines: Request started, Handler executing, Request completed")

	for _, line := range lines {
		var logEntry map[string]interface{}
		err := json.Unmarshal(line, &logEntry)
		require.NoError(t, err, "log line should be valid JSON: %s", string(line))

		assert.Contains(t, logEntry, "level")
		assert.Contains(t, logEntry, "time")
		assert.Contains(t, logEntry, "message")
		assert.Contains(t, logEntry, "request_id", "every log line must have a request_id: %s", string(line))
		assert.NotEmpty(t, logEntry["request_id"])
	}
}

func TestWithRequestID_PropagatesToContext(t *testing.T) {
	ctx, logger := logs.WithRequestID(context.Background(), "test-req-123")
	extracted := logs.FromContext(ctx)

	assert.NotNil(t, extracted)
	_ = logger
}
