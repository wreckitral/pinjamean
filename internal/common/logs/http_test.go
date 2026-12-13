package logs_test

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/stretchr/testify/require"
	"github.com/wreckitral/pinjamean/internal/common/logs"
)

func TestNewStructuredLogger_JSONAndRequestID(t *testing.T) {
	var buf bytes.Buffer
	testLogger := slog.New(slog.NewJSONHandler(&buf, nil))

	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(logs.NewStructuredLogger(testLogger))

	r.Get("/test", func(w http.ResponseWriter, req *http.Request) {
		entryLogger := logs.GetLogEntry(req)
		entryLogger.Info("Handler executing", "custom_field", "custom_val")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)

	lines := bytes.Split(bytes.TrimSpace(buf.Bytes()), []byte("\n"))
	require.Len(t, lines, 3, "expected 3 log lines: Request started, Handler executing, Request completed")

	for _, line := range lines {
		var logEntry map[string]any
		err := json.Unmarshal(line, &logEntry)
		require.NoError(t, err, "log line should be valid JSON: %s", string(line))

		require.Contains(t, logEntry, "level")
		require.Contains(t, logEntry, "time")
		require.Contains(t, logEntry, "msg")
		require.Contains(t, logEntry, "req_id", "every log line must have a req_id: %s", string(line))
		require.NotEmpty(t, logEntry["req_id"])
	}
}
