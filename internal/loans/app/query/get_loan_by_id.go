package query

import (
	"context"
	"log/slog"

	"github.com/wreckitral/pinjamean/internal/common/audit"
	"github.com/wreckitral/pinjamean/internal/common/decorator"
	"github.com/wreckitral/pinjamean/internal/identity/domain/account"
	"github.com/wreckitral/pinjamean/internal/loans/domain/loan"
)

type GetLoan struct {
	LoanUUID string

	ActorUUID string
	ActorRole string
}

type LoanView struct {
	UUID string

	BorrowerUUID   string
	OfficerUUID    string
	AssignedToUUID string

	LoanAmountIDR   int64
	TermMonths      int
	LoanType        loan.LoanType
	InterestRateAPR float64
	Status          loan.LoanStatus
}

type GetLoanByIDHandler decorator.QueryHandler[GetLoan, LoanView]

type getLoanByIDHandler struct {
	repo     loan.Repository
	recorder audit.AuditRecorder
}

func NewGetLoanByIDHandler(repo loan.Repository, recorder audit.AuditRecorder, logger *slog.Logger) GetLoanByIDHandler {
	if repo == nil {
		panic("nil repo")
	}
	if recorder == nil {
		panic("nil recorder")
	}

	return decorator.ApplyQueryDecorators[GetLoan, LoanView](
		getLoanByIDHandler{repo: repo, recorder: recorder},
		logger,
	)
}

func (h getLoanByIDHandler) Handle(ctx context.Context, query GetLoan) (LoanView, error) {
	l, err := h.repo.GetLoanByID(ctx, query.LoanUUID)
	if err != nil {
		return LoanView{}, err
	}

	switch query.ActorRole {
	case string(account.RoleCreditAnalyst), string(account.RoleSupervisor):
		// may view any loan
	case string(account.RoleOfficer):
		if l.OfficerUUID() != query.ActorUUID {
			return LoanView{}, h.denyView(ctx, query)
		}
	default:
		return LoanView{}, h.denyView(ctx, query)
	}

	if err := h.recorder.Record(ctx, audit.Event{
		ActorAccountUUID: query.ActorUUID,
		ActorRole:        query.ActorRole,
		Action:           "view",
		EntityType:       "loan",
		EntityUUID:       query.LoanUUID,
		Outcome:          audit.OutcomeSuccess,
	}); err != nil {
		return LoanView{}, err
	}

	return loanToView(l), nil
}

// denyView records a denied view attempt and returns the not-found error the
// caller should surface, since a loan the actor isn't allowed to see must
// look identical to one that doesn't exist.
func (h getLoanByIDHandler) denyView(ctx context.Context, query GetLoan) error {
	if err := h.recorder.Record(ctx, audit.Event{
		ActorAccountUUID: query.ActorUUID,
		ActorRole:        query.ActorRole,
		Action:           "view",
		EntityType:       "loan",
		EntityUUID:       query.LoanUUID,
		Outcome:          audit.OutcomeDenied,
	}); err != nil {
		return err
	}

	return loan.ErrLoanNotFound
}

func loanToView(l *loan.Loan) LoanView {
	return LoanView{
		UUID:            l.UUID(),
		BorrowerUUID:    l.BorrowerUUID(),
		OfficerUUID:     l.OfficerUUID(),
		AssignedToUUID:  l.AssignedToUUID(),
		LoanAmountIDR:   l.AmountIDR(),
		TermMonths:      l.TermMonths(),
		LoanType:        l.Type(),
		InterestRateAPR: l.InterestRateAPR(),
		Status:          l.Status(),
	}
}
