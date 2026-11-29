package ports_test

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"github.com/wreckitral/pinjamean/internal/common/audit"
	"github.com/wreckitral/pinjamean/internal/common/auth"
	"github.com/wreckitral/pinjamean/internal/loans/adapters"
	"github.com/wreckitral/pinjamean/internal/loans/app"
	"github.com/wreckitral/pinjamean/internal/loans/app/command"
	"github.com/wreckitral/pinjamean/internal/loans/app/query"
	"github.com/wreckitral/pinjamean/internal/loans/domain/loan"
	"github.com/wreckitral/pinjamean/internal/loans/ports"
)

var testSecret = []byte("super-secret-key-for-test-32bytes!")
var discardLogger = slog.New(slog.DiscardHandler)

func setupTestServer(repo loan.Repository) http.Handler {
	recorder := audit.NewMemoryRecorder()
	application := app.Application{
		Commands: app.Commands{
			SubmitLoan:   command.NewSubmitLoanHandler(repo, recorder, discardLogger),
			ReassignLoan: command.NewReassignLoanHandler(repo, recorder, discardLogger),
			ApproveLoan:  command.NewApproveLoanHandler(repo, recorder, discardLogger),
			RejectLoan:   command.NewRejectLoanHandler(repo, recorder, discardLogger),
		},
		Queries: app.Queries{
			GetLoanByID:     query.NewGetLoanByIDHandler(repo, recorder, discardLogger),
			GetPendingLoans: query.NewGetPendingLoansHandler(repo, discardLogger),
			GetMyLoans:      query.NewGetMyLoansHandler(repo, discardLogger),
		},
	}

	r := chi.NewRouter()
	secured := chi.NewRouter()
	secured.Use(auth.Middleware(testSecret))
	ports.HandlerFromMux(ports.NewHttpServer(application), secured)
	r.Mount("/", secured)

	return r
}

func issueToken(t *testing.T, accountUUID, role string) string {
	t.Helper()
	token, err := auth.IssueJWT(accountUUID, role, testSecret)
	require.NoError(t, err)
	return token
}

func TestGetPendingLoans_AuthAndRBAC(t *testing.T) {
	t.Parallel()

	repo := adapters.NewMemoryLoanRepository()
	router := setupTestServer(repo)

	t.Run("UnauthorizedWhenNoToken", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/loans/pending", nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		require.Equal(t, http.StatusUnauthorized, rec.Code)
	})

	t.Run("ForbiddenWhenOfficerAccessesPendingQueue", func(t *testing.T) {
		token := issueToken(t, uuid.NewString(), "officer")
		req := httptest.NewRequest(http.MethodGet, "/loans/pending", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		require.Equal(t, http.StatusForbidden, rec.Code)
	})

	t.Run("SuccessWhenAnalystAccessesPendingQueue", func(t *testing.T) {
		ctx := context.Background()
		now := time.Now()

		// Create 2 pending loans
		l1, err := loan.UnmarshalLoanFromDatabase(
			uuid.NewString(),
			uuid.NewString(),
			uuid.NewString(),
			uuid.NewString(),
			"",
			50_000_000,
			12,
			loan.TypeKTA,
			18.0,
			loan.LoanStatusPending,
			"",
			now.Add(1*time.Minute),
			now.Add(1*time.Minute),
		)
		require.NoError(t, err)
		require.NoError(t, repo.SaveLoan(ctx, l1))

		l2, err := loan.UnmarshalLoanFromDatabase(
			uuid.NewString(),
			uuid.NewString(),
			uuid.NewString(),
			uuid.NewString(),
			"",
			75_000_000,
			24,
			loan.TypeKKB,
			6.5,
			loan.LoanStatusPending,
			"",
			now.Add(2*time.Minute),
			now.Add(2*time.Minute),
		)
		require.NoError(t, err)
		require.NoError(t, repo.SaveLoan(ctx, l2))

		token := issueToken(t, uuid.NewString(), "credit_analyst")
		req := httptest.NewRequest(http.MethodGet, "/loans/pending?page=1&limit=10", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		require.Equal(t, http.StatusOK, rec.Code)

		var resp ports.PaginatedLoansResponse
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
		require.Len(t, resp.Items, 2)
		require.Equal(t, int64(2), resp.Pagination.Total)
		require.Equal(t, 1, resp.Pagination.Page)
		require.Equal(t, 10, resp.Pagination.Limit)
		require.Equal(t, 1, resp.Pagination.TotalPages)
		// FIFO order
		require.Equal(t, l1.UUID(), resp.Items[0].Uuid.String())
		require.Equal(t, l2.UUID(), resp.Items[1].Uuid.String())
	})
}

func TestGetLoanByUuid_Authorization(t *testing.T) {
	t.Parallel()

	repo := adapters.NewMemoryLoanRepository()
	router := setupTestServer(repo)

	officerA := uuid.NewString()
	officerB := uuid.NewString()
	now := time.Now()
	ctx := context.Background()

	l, err := loan.UnmarshalLoanFromDatabase(
		uuid.NewString(),
		uuid.NewString(),
		officerA,
		officerA,
		"",
		30_000_000,
		12,
		loan.TypeKTA,
		18.0,
		loan.LoanStatusPending,
		"",
		now,
		now,
	)
	require.NoError(t, err)
	require.NoError(t, repo.SaveLoan(ctx, l))

	t.Run("UnauthorizedWhenNoToken", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/loans/"+l.UUID(), nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		require.Equal(t, http.StatusUnauthorized, rec.Code)
	})

	t.Run("NotFoundWhenOfficerRequestsAnotherOfficersLoan", func(t *testing.T) {
		token := issueToken(t, officerB, "officer")
		req := httptest.NewRequest(http.MethodGet, "/loans/"+l.UUID(), nil)
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		require.Equal(t, http.StatusNotFound, rec.Code)
	})

	t.Run("SuccessWhenOfficerRequestsOwnLoan", func(t *testing.T) {
		token := issueToken(t, officerA, "officer")
		req := httptest.NewRequest(http.MethodGet, "/loans/"+l.UUID(), nil)
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		require.Equal(t, http.StatusOK, rec.Code)

		var resp ports.LoanResponse
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
		require.Equal(t, l.UUID(), resp.Uuid.String())
	})

	t.Run("SuccessWhenCreditAnalystRequestsAnyLoan", func(t *testing.T) {
		token := issueToken(t, uuid.NewString(), "credit_analyst")
		req := httptest.NewRequest(http.MethodGet, "/loans/"+l.UUID(), nil)
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		require.Equal(t, http.StatusOK, rec.Code)
	})

	t.Run("SuccessWhenSupervisorRequestsAnyLoan", func(t *testing.T) {
		token := issueToken(t, uuid.NewString(), "supervisor")
		req := httptest.NewRequest(http.MethodGet, "/loans/"+l.UUID(), nil)
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		require.Equal(t, http.StatusOK, rec.Code)
	})

	t.Run("NotFoundWhenLoanDoesNotExist", func(t *testing.T) {
		token := issueToken(t, uuid.NewString(), "supervisor")
		req := httptest.NewRequest(http.MethodGet, "/loans/"+uuid.NewString(), nil)
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		require.Equal(t, http.StatusNotFound, rec.Code)
	})
}

func TestApproveLoan_MakerChecker(t *testing.T) {
	t.Parallel()

	repo := adapters.NewMemoryLoanRepository()
	router := setupTestServer(repo)

	officer := uuid.NewString()
	now := time.Now()
	ctx := context.Background()

	l, err := loan.UnmarshalLoanFromDatabase(
		uuid.NewString(),
		uuid.NewString(),
		officer,
		officer,
		"",
		30_000_000,
		12,
		loan.TypeKTA,
		18.0,
		loan.LoanStatusPending,
		"",
		now,
		now,
	)
	require.NoError(t, err)
	require.NoError(t, repo.SaveLoan(ctx, l))

	t.Run("ForbiddenWhenSubmitterApprovesOwnLoan", func(t *testing.T) {
		token := issueToken(t, officer, "credit_analyst")
		req := httptest.NewRequest(http.MethodPost, "/loans/"+l.UUID()+"/approval", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		require.Equal(t, http.StatusForbidden, rec.Code)
	})

	t.Run("SuccessWhenDifferentAnalystApproves", func(t *testing.T) {
		token := issueToken(t, uuid.NewString(), "credit_analyst")
		req := httptest.NewRequest(http.MethodPost, "/loans/"+l.UUID()+"/approval", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		require.Equal(t, http.StatusNoContent, rec.Code)
	})
}

func TestRejectLoan_MakerChecker(t *testing.T) {
	t.Parallel()

	repo := adapters.NewMemoryLoanRepository()
	router := setupTestServer(repo)

	officer := uuid.NewString()
	now := time.Now()
	ctx := context.Background()

	l, err := loan.UnmarshalLoanFromDatabase(
		uuid.NewString(),
		uuid.NewString(),
		officer,
		officer,
		"",
		30_000_000,
		12,
		loan.TypeKTA,
		18.0,
		loan.LoanStatusPending,
		"",
		now,
		now,
	)
	require.NoError(t, err)
	require.NoError(t, repo.SaveLoan(ctx, l))

	body := func() *bytes.Reader {
		b, err := json.Marshal(ports.RejectLoanRequest{Reason: "insufficient income"})
		require.NoError(t, err)
		return bytes.NewReader(b)
	}

	t.Run("ForbiddenWhenSubmitterRejectsOwnLoan", func(t *testing.T) {
		token := issueToken(t, officer, "credit_analyst")
		req := httptest.NewRequest(http.MethodPost, "/loans/"+l.UUID()+"/rejection", body())
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		require.Equal(t, http.StatusForbidden, rec.Code)
	})

	t.Run("SuccessWhenDifferentAnalystRejects", func(t *testing.T) {
		token := issueToken(t, uuid.NewString(), "credit_analyst")
		req := httptest.NewRequest(http.MethodPost, "/loans/"+l.UUID()+"/rejection", body())
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		require.Equal(t, http.StatusNoContent, rec.Code)
	})
}

func TestGetMyLoans_AuthAndFiltering(t *testing.T) {
	t.Parallel()

	repo := adapters.NewMemoryLoanRepository()
	router := setupTestServer(repo)

	officerA := uuid.NewString()
	officerB := uuid.NewString()
	now := time.Now()
	ctx := context.Background()

	// Seed Officer A: 1 pending, 1 approved
	lPending, err := loan.UnmarshalLoanFromDatabase(
		uuid.NewString(),
		uuid.NewString(),
		officerA,
		officerA,
		"",
		30_000_000,
		12,
		loan.TypeKTA,
		18.0,
		loan.LoanStatusPending,
		"",
		now.Add(1*time.Minute),
		now.Add(1*time.Minute),
	)
	require.NoError(t, err)
	require.NoError(t, repo.SaveLoan(ctx, lPending))

	lApproved, err := loan.UnmarshalLoanFromDatabase(
		uuid.NewString(),
		uuid.NewString(),
		officerA,
		officerA,
		uuid.NewString(),
		40_000_000,
		24,
		loan.TypeKKB,
		6.5,
		loan.LoanStatusApproved,
		"",
		now.Add(2*time.Minute),
		now.Add(2*time.Minute),
	)
	require.NoError(t, err)
	require.NoError(t, repo.SaveLoan(ctx, lApproved))

	// Seed Officer B: 1 pending
	lOther, err := loan.UnmarshalLoanFromDatabase(
		uuid.NewString(),
		uuid.NewString(),
		officerB,
		officerB,
		"",
		100_000_000,
		36,
		loan.TypeKPR,
		8.5,
		loan.LoanStatusPending,
		"",
		now.Add(3*time.Minute),
		now.Add(3*time.Minute),
	)
	require.NoError(t, err)
	require.NoError(t, repo.SaveLoan(ctx, lOther))

	t.Run("UnauthorizedWhenNoToken", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/loans/my-loans", nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		require.Equal(t, http.StatusUnauthorized, rec.Code)
	})

	t.Run("ForbiddenWhenAnalystAccessesOfficerLoans", func(t *testing.T) {
		token := issueToken(t, uuid.NewString(), "credit_analyst")
		req := httptest.NewRequest(http.MethodGet, "/loans/my-loans", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		require.Equal(t, http.StatusForbidden, rec.Code)
	})

	t.Run("SuccessReturnsOfficerLoansInLIFOOrder", func(t *testing.T) {
		token := issueToken(t, officerA, "officer")
		req := httptest.NewRequest(http.MethodGet, "/loans/my-loans", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		require.Equal(t, http.StatusOK, rec.Code)

		var resp ports.PaginatedLoansResponse
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
		require.Len(t, resp.Items, 2)
		require.Equal(t, int64(2), resp.Pagination.Total)
		// LIFO: newest first
		require.Equal(t, lApproved.UUID(), resp.Items[0].Uuid.String())
		require.Equal(t, lPending.UUID(), resp.Items[1].Uuid.String())
	})

	t.Run("SuccessFiltersOfficerLoansByStatus", func(t *testing.T) {
		token := issueToken(t, officerA, "officer")
		req := httptest.NewRequest(http.MethodGet, "/loans/my-loans?status=PENDING", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		require.Equal(t, http.StatusOK, rec.Code)

		var resp ports.PaginatedLoansResponse
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
		require.Len(t, resp.Items, 1)
		require.Equal(t, int64(1), resp.Pagination.Total)
		require.Equal(t, lPending.UUID(), resp.Items[0].Uuid.String())
	})
}
