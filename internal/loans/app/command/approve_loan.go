package command

import (
	"context"
	"errors"
	"log/slog"

	"github.com/wreckitral/pinjamean/internal/common/audit"
	"github.com/wreckitral/pinjamean/internal/common/decorator"
	"github.com/wreckitral/pinjamean/internal/loans/domain/loan"
)

type ApproveLoan struct {
	LoanUUID string

	ApproverUUID string
	ActorRole    string
}

type approveLoanHandler struct {
	repo     loan.Repository
	recorder audit.AuditRecorder
}

type ApproveLoanHandler decorator.CommandHandler[ApproveLoan]

func NewApproveLoanHandler(repo loan.Repository, recorder audit.AuditRecorder, logger *slog.Logger) ApproveLoanHandler {
	if repo == nil {
		panic("nil repo")
	}
	if recorder == nil {
		panic("nil recorder")
	}

	return decorator.ApplyCommandDecorators[ApproveLoan](
		approveLoanHandler{repo: repo, recorder: recorder},
		logger,
	)
}

func (h approveLoanHandler) Handle(ctx context.Context, cmd ApproveLoan) (err error) {
	l, err := h.repo.GetLoanByID(ctx, cmd.LoanUUID)
	if err != nil {
		return err
	}

	if err := l.Approve(cmd.ApproverUUID); err != nil {
		if errors.Is(err, loan.ErrMakerCannotBeChecker) {
			if auditErr := h.recorder.Record(ctx, audit.Event{
				ActorAccountUUID: cmd.ApproverUUID,
				ActorRole:        cmd.ActorRole,
				Action:           "approve",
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
		ActorAccountUUID: cmd.ApproverUUID,
		ActorRole:        cmd.ActorRole,
		Action:           "approve",
		EntityType:       "loan",
		EntityUUID:       cmd.LoanUUID,
		Outcome:          audit.OutcomeSuccess,
	})
}
