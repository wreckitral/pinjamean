package ports

import (
	"fmt"
	"net/http"

	"github.com/go-chi/render"
	"github.com/google/uuid"
	"github.com/wreckitral/pinjamean/internal/common/auth"
	"github.com/wreckitral/pinjamean/internal/common/server/httperr"
	"github.com/wreckitral/pinjamean/internal/identity/domain/account"
	"github.com/wreckitral/pinjamean/internal/loans/app"
	"github.com/wreckitral/pinjamean/internal/loans/app/command"
	"github.com/wreckitral/pinjamean/internal/loans/app/query"
	"github.com/wreckitral/pinjamean/internal/loans/domain/loan"

	openapi_types "github.com/oapi-codegen/runtime/types"
)

type HttpServer struct {
	app app.Application
}

func NewHttpServer(app app.Application) HttpServer {
	return HttpServer{app}
}

func (h HttpServer) SubmitLoan(w http.ResponseWriter, r *http.Request) {
	claims, err := auth.ClaimsFromContext(r.Context())
	if err != nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	if claims.Role != string(account.RoleOfficer) {
		httperr.Forbidden("not-an-officer", nil, w, r)
		return
	}

	req := SubmitLoanRequest{}
	if err := render.Decode(r, &req); err != nil {
		httperr.BadRequest("invalid-request", err, w, r)
		return
	}

	domainType, err := apiLoanTypeToDomain(req.LoanType)
	if err != nil {
		httperr.BadRequest("invalid-loan-type", err, w, r)
		return
	}

	cmd := command.SubmitLoan{
		LoanUUID:      uuid.New().String(),
		BorrowerUUID:  req.BorrowerUuid.String(),
		LoanAmountIDR: req.AmountIdr,
		TermMonths:    req.TermMonths,
		LoanType:      domainType,
	}
	cmd.OfficerUUID = claims.AccountUUID

	if err := h.app.Commands.SubmitLoan.Handle(r.Context(), cmd); err != nil {
		httperr.RespondWithSlugError(err, w, r)
		return
	}

	w.Header().Set("content-location", "/loans/"+cmd.LoanUUID)
	w.WriteHeader(http.StatusNoContent)
}

func (h HttpServer) GetPendingLoans(w http.ResponseWriter, r *http.Request, params GetPendingLoansParams) {
	claims, err := auth.ClaimsFromContext(r.Context())
	if err != nil {
		httperr.Unauthorised("unauthenticated", err, w, r)
		return
	}

	if claims.Role != string(account.RoleCreditAnalyst) {
		httperr.Forbidden("not-a-credit-analyst", nil, w, r)
		return
	}

	page := 1
	if params.Page != nil {
		page = *params.Page
	}
	limit := 10
	if params.Limit != nil {
		limit = *params.Limit
	}

	view, err := h.app.Queries.GetPendingLoans.Handle(r.Context(), query.GetPendingLoans{
		Page:  page,
		Limit: limit,
	})
	if err != nil {
		httperr.RespondWithSlugError(err, w, r)
		return
	}

	resp, err := paginatedViewToResponse(view)
	if err != nil {
		httperr.InternalError("response-mapping-failed", err, w, r)
		return
	}

	render.Respond(w, r, resp)
}

func (h HttpServer) GetMyLoans(w http.ResponseWriter, r *http.Request, params GetMyLoansParams) {
	claims, err := auth.ClaimsFromContext(r.Context())
	if err != nil {
		httperr.Unauthorised("unauthenticated", err, w, r)
		return
	}

	if claims.Role != string(account.RoleOfficer) {
		httperr.Forbidden("not-an-officer", nil, w, r)
		return
	}

	page := 1
	if params.Page != nil {
		page = *params.Page
	}
	limit := 10
	if params.Limit != nil {
		limit = *params.Limit
	}

	var status *loan.LoanStatus
	if params.Status != nil {
		s := loan.LoanStatus(*params.Status)
		status = &s
	}

	view, err := h.app.Queries.GetMyLoans.Handle(r.Context(), query.GetMyLoans{
		OfficerUUID: claims.AccountUUID,
		Status:      status,
		Page:        page,
		Limit:       limit,
	})
	if err != nil {
		httperr.RespondWithSlugError(err, w, r)
		return
	}

	resp, err := paginatedViewToResponse(view)
	if err != nil {
		httperr.InternalError("response-mapping-failed", err, w, r)
		return
	}

	render.Respond(w, r, resp)
}

func (h HttpServer) GetLoanByUuid(w http.ResponseWriter, r *http.Request, uuid openapi_types.UUID) {
	claims, err := auth.ClaimsFromContext(r.Context())
	if err != nil {
		httperr.Unauthorised("unauthenticated", err, w, r)
		return
	}

	view, err := h.app.Queries.GetLoanByID.Handle(r.Context(), query.GetLoan{
		LoanUUID: uuid.String(),
	})

	if err != nil {
		httperr.RespondWithSlugError(err, w, r)
		return
	}

	switch claims.Role {
	case string(account.RoleCreditAnalyst), string(account.RoleSupervisor):
		// may view any loan
	case string(account.RoleOfficer):
		if view.OfficerUUID != claims.AccountUUID {
			httperr.NotFound("loan-not-found", nil, w, r)
			return
		}
	default:
		httperr.NotFound("loan-not-found", nil, w, r)
		return
	}

	resp, err := appLoanToResponse(view)
	if err != nil {
		httperr.InternalError("response-mapping-failed", err, w, r)
		return
	}

	render.Respond(w, r, resp)
}

func (h HttpServer) ReassignLoan(w http.ResponseWriter, r *http.Request, loanUUID openapi_types.UUID) {
	claims, err := auth.ClaimsFromContext(r.Context())
	if err != nil {
		httperr.Unauthorised("unauthenticated", err, w, r)
		return
	}

	if claims.Role != string(account.RoleSupervisor) {
		httperr.Forbidden("not-a-supervisor", nil, w, r)
		return
	}

	req := ReassignLoanRequest{}
	if err := render.Decode(r, &req); err != nil {
		httperr.BadRequest("invalid-request", err, w, r)
		return
	}

	if err := h.app.Commands.ReassignLoan.Handle(r.Context(), command.ReassignLoan{
		LoanUUID:       loanUUID.String(),
		ReassignToUUID: req.AssignedToUuid.String(),
	}); err != nil {
		httperr.RespondWithSlugError(err, w, r)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h HttpServer) ApproveLoan(w http.ResponseWriter, r *http.Request, loanUUID openapi_types.UUID) {
	claims, err := auth.ClaimsFromContext(r.Context())
	if err != nil {
		httperr.Unauthorised("unauthenticated", err, w, r)
		return
	}

	if claims.Role != string(account.RoleCreditAnalyst) {
		httperr.Forbidden("not-a-credit-analyst", nil, w, r)
		return
	}

	if err := h.app.Commands.ApproveLoan.Handle(r.Context(), command.ApproveLoan{
		LoanUUID: loanUUID.String(), ApproverUUID: claims.AccountUUID,
	}); err != nil {
		httperr.RespondWithSlugError(err, w, r)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h HttpServer) RejectLoan(w http.ResponseWriter, r *http.Request, loanUUID openapi_types.UUID) {
	claims, err := auth.ClaimsFromContext(r.Context())
	if err != nil {
		httperr.Unauthorised("unauthenticated", err, w, r)
		return
	}

	if claims.Role != string(account.RoleCreditAnalyst) {
		httperr.Forbidden("not-a-credit-analyst", nil, w, r)
		return
	}

	req := RejectLoanRequest{}
	if err := render.Decode(r, &req); err != nil {
		httperr.BadRequest("invalid-request", err, w, r)
		return
	}

	if err := h.app.Commands.RejectLoan.Handle(r.Context(), command.RejectLoan{
		LoanUUID: loanUUID.String(), AnalystUUID: claims.AccountUUID, Reason: req.Reason,
	}); err != nil {
		httperr.RespondWithSlugError(err, w, r)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func appLoanToResponse(appLoan query.LoanView) (LoanResponse, error) {
	loanUuid, err := uuid.Parse(appLoan.UUID)
	if err != nil {
		return LoanResponse{}, fmt.Errorf("invalid loan UUID %q: %w", appLoan.UUID, err)
	}

	borrowerUuid, err := uuid.Parse(appLoan.BorrowerUUID)
	if err != nil {
		return LoanResponse{}, fmt.Errorf("invalid borrower UUID %q: %w", appLoan.BorrowerUUID, err)
	}
	officerUuid, err := uuid.Parse(appLoan.OfficerUUID)
	if err != nil {
		return LoanResponse{}, fmt.Errorf("invalid officer UUID %q: %w", appLoan.OfficerUUID, err)
	}
	assignedToUuid, err := uuid.Parse(appLoan.AssignedToUUID)
	if err != nil {
		return LoanResponse{}, fmt.Errorf("invalid assigned-to UUID %q: %w", appLoan.AssignedToUUID, err)
	}

	apiType, err := domainLoanTypeToAPI(appLoan.LoanType)
	if err != nil {
		return LoanResponse{}, err
	}

	return LoanResponse{
		Uuid:            loanUuid,
		BorrowerUuid:    borrowerUuid,
		OfficerUuid:     officerUuid,
		AssignedToUuid:  assignedToUuid,
		AmountIdr:       appLoan.LoanAmountIDR,
		TermMonths:      appLoan.TermMonths,
		LoanType:        apiType,
		InterestRateApr: float32(appLoan.InterestRateAPR),
		Status:          string(appLoan.Status),
	}, nil
}

func paginatedViewToResponse(view query.PaginatedLoansView) (PaginatedLoansResponse, error) {
	items := make([]LoanResponse, 0, len(view.Items))
	for _, item := range view.Items {
		r, err := appLoanToResponse(item)
		if err != nil {
			return PaginatedLoansResponse{}, err
		}
		items = append(items, r)
	}

	return PaginatedLoansResponse{
		Items: items,
		Pagination: PaginationMetadata{
			Page:       view.Page,
			Limit:      view.Limit,
			Total:      view.Total,
			TotalPages: view.TotalPages,
		},
	}, nil
}

// apiLoanTypeToDomain converts an incoming request's LoanType into the
// domain's own type, before it's handed to loan.NewLoan.
func apiLoanTypeToDomain(t LoanType) (loan.LoanType, error) {
	switch t {
	case KPR:
		return loan.TypeKPR, nil
	case KKB:
		return loan.TypeKKB, nil
	case KTA:
		return loan.TypeKTA, nil
	case KMG:
		return loan.TypeKMG, nil
	case KMK:
		return loan.TypeKMK, nil
	case KUR:
		return loan.TypeKUR, nil
	default:
		return "", fmt.Errorf("no domain mapping for API loan type %q", t)
	}
}

// domainLoanTypeToAPI converts the domain's LoanType into the wire-format
// enum generated from the OpenAPI spec.
func domainLoanTypeToAPI(t loan.LoanType) (LoanType, error) {
	switch t {
	case loan.TypeKPR:
		return KPR, nil
	case loan.TypeKKB:
		return KKB, nil
	case loan.TypeKTA:
		return KTA, nil
	case loan.TypeKMG:
		return KMG, nil
	case loan.TypeKMK:
		return KMK, nil
	case loan.TypeKUR:
		return KUR, nil
	default:
		return "", fmt.Errorf("no API mapping for domain loan type %q", t)
	}
}
