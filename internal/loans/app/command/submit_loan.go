package command

import (
	"context"
	"log/slog"

	"github.com/wreckitral/pinjamean/internal/common/audit"
	"github.com/wreckitral/pinjamean/internal/common/decorator"
	"github.com/wreckitral/pinjamean/internal/loans/domain/loan"
)

type SubmitLoan struct {
	LoanUUID string

	BorrowerUUID  string
	OfficerUUID   string
	LoanAmountIDR int64
	TermMonths    int
	LoanType      loan.LoanType
	ActorRole     string
}

type submitLoanHandler struct {
	repo     loan.Repository
	recorder audit.AuditRecorder
}

type SubmitLoanHandler decorator.CommandHandler[SubmitLoan]

func NewSubmitLoanHandler(repo loan.Repository, recorder audit.AuditRecorder, logger *slog.Logger) SubmitLoanHandler {
	if repo == nil {
		panic("nil repo")
	}
	if recorder == nil {
		panic("nil recorder")
	}

	return decorator.ApplyCommandDecorators[SubmitLoan](
		submitLoanHandler{repo: repo, recorder: recorder},
		logger,
	)
}

func (h submitLoanHandler) Handle(ctx context.Context, cmd SubmitLoan) (err error) {
	l, err := loan.NewLoan(cmd.LoanUUID, cmd.BorrowerUUID, cmd.OfficerUUID, cmd.OfficerUUID, cmd.LoanAmountIDR, cmd.TermMonths, cmd.LoanType)
	if err != nil {
		return err
	}

	if err := h.repo.SaveLoan(ctx, l); err != nil {
		return err
	}

	return h.recorder.Record(ctx, audit.Event{
		ActorAccountUUID: cmd.OfficerUUID,
		ActorRole:        cmd.ActorRole,
		Action:           "submit",
		EntityType:       "loan",
		EntityUUID:       cmd.LoanUUID,
		Outcome:          audit.OutcomeSuccess,
	})
}
