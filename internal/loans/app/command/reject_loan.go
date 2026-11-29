package command

import (
	"context"
	"errors"
	"log/slog"

	"github.com/wreckitral/pinjamean/internal/common/audit"
	"github.com/wreckitral/pinjamean/internal/common/decorator"
	"github.com/wreckitral/pinjamean/internal/loans/domain/loan"
)

type RejectLoan struct {
	LoanUUID    string
	AnalystUUID string
	Reason      string
	ActorRole   string
}

type rejectLoanHandler struct {
	repo     loan.Repository
	recorder audit.AuditRecorder
}

type RejectLoanHandler decorator.CommandHandler[RejectLoan]

func NewRejectLoanHandler(repo loan.Repository, recorder audit.AuditRecorder, logger *slog.Logger) RejectLoanHandler {
	if repo == nil {
		panic("nil repo")
	}
	if recorder == nil {
		panic("nil recorder")
	}

	return decorator.ApplyCommandDecorators[RejectLoan](rejectLoanHandler{repo: repo, recorder: recorder}, logger)
}

func (h rejectLoanHandler) Handle(ctx context.Context, cmd RejectLoan) error {
	l, err := h.repo.GetLoanByID(ctx, cmd.LoanUUID)
	if err != nil {
		return err
	}

	if err := l.Reject(cmd.AnalystUUID, cmd.Reason); err != nil {
		if errors.Is(err, loan.ErrMakerCannotBeChecker) {
			if auditErr := h.recorder.Record(ctx, audit.Event{
				ActorAccountUUID: cmd.AnalystUUID,
				ActorRole:        cmd.ActorRole,
				Action:           "reject",
				EntityType:       "loan",
				EntityUUID:       cmd.LoanUUID,
				Outcome:          audit.OutcomeDenied,
			}); auditErr != nil {
				return auditErr
			}
		}
		return err
	}

	if err := h.repo.SaveLoan(ctx, l); err != nil {
		return err
	}

	return h.recorder.Record(ctx, audit.Event{
		ActorAccountUUID: cmd.AnalystUUID,
		ActorRole:        cmd.ActorRole,
		Action:           "reject",
		EntityType:       "loan",
		EntityUUID:       cmd.LoanUUID,
		Outcome:          audit.OutcomeSuccess,
	})
}
