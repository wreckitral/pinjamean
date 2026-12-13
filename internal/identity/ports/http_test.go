package ports_test

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"github.com/wreckitral/pinjamean/internal/identity/adapters"
	"github.com/wreckitral/pinjamean/internal/identity/app"
	"github.com/wreckitral/pinjamean/internal/identity/app/command"
	"github.com/wreckitral/pinjamean/internal/identity/app/query"
	"github.com/wreckitral/pinjamean/internal/identity/domain/account"
	"github.com/wreckitral/pinjamean/internal/identity/ports"
	"golang.org/x/crypto/bcrypt"
)

var discardLogger = slog.New(slog.DiscardHandler)
var testSecret = []byte("super-secret-key-for-test-32bytes!")

func setupTestServer(repo account.Repository) ports.HttpServer {
	application := app.Application{
		Commands: app.Commands{
			SaveAccount: command.NewSaveAccountHandler(repo, discardLogger),
		},
		Queries: app.Queries{
			GetAccountByEmail: query.NewGetAccountByEmailHandler(repo, discardLogger),
			Login:             query.NewLoginHandler(repo, testSecret, discardLogger),
		},
	}
	return ports.NewHttpServer(application)
}

func TestSaveAccount(t *testing.T) {
	t.Parallel()

	t.Run("Success", func(t *testing.T) {
		t.Parallel()

		repo := adapters.NewMemoryAccountRepository()
		h := setupTestServer(repo)

		body, err := json.Marshal(ports.SaveAccountRequest{
			Uuid:     uuid.New(),
			Email:    "udin@gmail.com",
			Password: ptr("password123"),
			Role:     ports.Officer,
		})
		require.NoError(t, err)

		req := httptest.NewRequest(http.MethodPost, "/accounts", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		h.SaveAccount(rec, req)

		require.Equal(t, http.StatusNoContent, rec.Code)
		require.NotEmpty(t, rec.Header().Get("content-location"))

		saved, err := repo.GetAccountByEmail(context.Background(), "udin@gmail.com")
		require.NoError(t, err)
		require.NotNil(t, saved)
	})

	t.Run("MissingPassword", func(t *testing.T) {
		t.Parallel()

		repo := adapters.NewMemoryAccountRepository()
		h := setupTestServer(repo)

		body, err := json.Marshal(ports.SaveAccountRequest{
			Uuid:  uuid.New(),
			Email: "udin@gmail.com",
			Role:  ports.Officer,
		})
		require.NoError(t, err)

		req := httptest.NewRequest(http.MethodPost, "/accounts", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		h.SaveAccount(rec, req)

		require.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("InvalidJSON", func(t *testing.T) {
		t.Parallel()

		repo := adapters.NewMemoryAccountRepository()
		h := setupTestServer(repo)

		req := httptest.NewRequest(http.MethodPost, "/accounts", bytes.NewReader([]byte("{not-json")))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		h.SaveAccount(rec, req)

		require.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("DuplicateEmailReturnsBadRequest", func(t *testing.T) {
		t.Parallel()

		repo := adapters.NewMemoryAccountRepository()
		h := setupTestServer(repo)

		body, err := json.Marshal(ports.SaveAccountRequest{
			Uuid:     uuid.New(),
			Email:    "udin@gmail.com",
			Password: ptr("password123"),
			Role:     ports.Officer,
		})
		require.NoError(t, err)

		req := httptest.NewRequest(http.MethodPost, "/accounts", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		h.SaveAccount(rec, req)
		require.Equal(t, http.StatusNoContent, rec.Code)

		req2 := httptest.NewRequest(http.MethodPost, "/accounts", bytes.NewReader(body))
		req2.Header.Set("Content-Type", "application/json")
		rec2 := httptest.NewRecorder()
		h.SaveAccount(rec2, req2)
		require.Equal(t, http.StatusBadRequest, rec2.Code)
	})
}

func TestGetAccountByEmail(t *testing.T) {
	t.Parallel()

	t.Run("Found", func(t *testing.T) {
		t.Parallel()

		repo := adapters.NewMemoryAccountRepository()
		h := setupTestServer(repo)

		passwordHash := "$2a$10$abcdefghijklmnopqrstuv"
		id := uuid.NewString()
		a, err := account.NewAccount(id, "udin@gmail.com", passwordHash, account.RoleOfficer)
		require.NoError(t, err)
		require.NoError(t, repo.SaveAccount(context.Background(), a))

		req := httptest.NewRequest(http.MethodGet, "/accounts/udin@gmail.com", nil)
		rec := httptest.NewRecorder()
		h.GetAccountByEmail(rec, req, "udin@gmail.com")

		require.Equal(t, http.StatusOK, rec.Code)

		var resp ports.AccountResponse
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
		require.Equal(t, id, resp.Uuid.String())
		require.Equal(t, ports.Officer, resp.Role)
	})

	t.Run("NotFound", func(t *testing.T) {
		t.Parallel()

		repo := adapters.NewMemoryAccountRepository()
		h := setupTestServer(repo)

		req := httptest.NewRequest(http.MethodGet, "/accounts/ghost@gmail.com", nil)
		rec := httptest.NewRecorder()
		h.GetAccountByEmail(rec, req, "ghost@gmail.com")

		require.Equal(t, http.StatusNotFound, rec.Code)
	})
}

func TestLoginHandler(t *testing.T) {
	t.Parallel()

	seed := func(t *testing.T, repo *adapters.MemoryAccountRepository) {
		t.Helper()
		a, err := account.NewAccount(uuid.NewString(), "udin@gmail.com", mustHash(t, "password123"), account.RoleOfficer)
		require.NoError(t, err)
		require.NoError(t, repo.SaveAccount(context.Background(), a))
	}

	t.Run("Success", func(t *testing.T) {
		t.Parallel()

		repo := adapters.NewMemoryAccountRepository()
		seed(t, repo)
		login := query.NewLoginHandler(repo, testSecret, discardLogger)
		handler := ports.LoginHandler(login)

		body, err := json.Marshal(ports.LoginRequest{Email: "udin@gmail.com", Password: "password123"})
		require.NoError(t, err)

		req := httptest.NewRequest(http.MethodPost, "/auth/login", bytes.NewReader(body))
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		require.Equal(t, http.StatusOK, rec.Code)

		var resp ports.LoginResponse
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
		require.NotEmpty(t, resp.AccessToken)
		require.Equal(t, "Bearer", resp.TokenType)
	})

	t.Run("WrongPassword", func(t *testing.T) {
		t.Parallel()

		repo := adapters.NewMemoryAccountRepository()
		seed(t, repo)
		login := query.NewLoginHandler(repo, testSecret, discardLogger)
		handler := ports.LoginHandler(login)

		body, err := json.Marshal(ports.LoginRequest{Email: "udin@gmail.com", Password: "wrong"})
		require.NoError(t, err)

		req := httptest.NewRequest(http.MethodPost, "/auth/login", bytes.NewReader(body))
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		require.Equal(t, http.StatusUnauthorized, rec.Code)
	})

	t.Run("InvalidJSON", func(t *testing.T) {
		t.Parallel()

		repo := adapters.NewMemoryAccountRepository()
		login := query.NewLoginHandler(repo, testSecret, discardLogger)
		handler := ports.LoginHandler(login)

		req := httptest.NewRequest(http.MethodPost, "/auth/login", bytes.NewReader([]byte("{not-json")))
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		require.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("MethodNotAllowed", func(t *testing.T) {
		t.Parallel()

		repo := adapters.NewMemoryAccountRepository()
		login := query.NewLoginHandler(repo, testSecret, discardLogger)
		handler := ports.LoginHandler(login)

		req := httptest.NewRequest(http.MethodGet, "/auth/login", nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		require.Equal(t, http.StatusMethodNotAllowed, rec.Code)
	})
}

func ptr(s string) *string { return &s }

func mustHash(t *testing.T, password string) string {
	t.Helper()
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	require.NoError(t, err)
	return string(hash)
}
