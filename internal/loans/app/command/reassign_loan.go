package command

import (
	"context"
	"log/slog"

	"github.com/wreckitral/pinjamean/internal/common/audit"
	"github.com/wreckitral/pinjamean/internal/common/decorator"
	"github.com/wreckitral/pinjamean/internal/loans/domain/loan"
)

type ReassignLoan struct {
	LoanUUID string

	ReassignToUUID   string
	ReassignedByUUID string
	ActorRole        string
}

type reassignLoanHandler struct {
	repo     loan.Repository
	recorder audit.AuditRecorder
}

type ReassignLoanHandler decorator.CommandHandler[ReassignLoan]

func NewReassignLoanHandler(repo loan.Repository, recorder audit.AuditRecorder, logger *slog.Logger) ReassignLoanHandler {
	if repo == nil {
		panic("nil repo")
	}
	if recorder == nil {
		panic("nil recorder")
	}

	return decorator.ApplyCommandDecorators[ReassignLoan](
		reassignLoanHandler{repo: repo, recorder: recorder},
		logger,
	)
}

func (h reassignLoanHandler) Handle(ctx context.Context, cmd ReassignLoan) (err error) {
	l, err := h.repo.GetLoanByID(ctx, cmd.LoanUUID)
	if err != nil {
		return err
	}

	if err := l.Reassign(cmd.ReassignToUUID); err != nil {
		return err
	}

	if err := h.repo.SaveLoan(ctx, l); err != nil {
		return err
	}

	return h.recorder.Record(ctx, audit.Event{
		ActorAccountUUID: cmd.ReassignedByUUID,
		ActorRole:        cmd.ActorRole,
		Action:           "reassign",
		EntityType:       "loan",
		EntityUUID:       cmd.LoanUUID,
		Outcome:          audit.OutcomeSuccess,
	})
}
