package query

import (
	"context"
	"log/slog"
	"math"

	"github.com/wreckitral/pinjamean/internal/common/decorator"
	"github.com/wreckitral/pinjamean/internal/loans/domain/loan"
)

type GetPendingLoans struct {
	Page  int
	Limit int
}

type PaginatedLoansView struct {
	Items      []LoanView
	Page       int
	Limit      int
	Total      int64
	TotalPages int
}

type GetPendingLoansHandler decorator.QueryHandler[GetPendingLoans, PaginatedLoansView]

type getPendingLoansHandler struct {
	repo loan.Repository
}

func NewGetPendingLoansHandler(repo loan.Repository, logger *slog.Logger) GetPendingLoansHandler {
	if repo == nil {
		panic("nil repo")
	}

	return decorator.ApplyQueryDecorators[GetPendingLoans, PaginatedLoansView](
		getPendingLoansHandler{repo: repo},
		logger,
	)
}

func (h getPendingLoansHandler) Handle(ctx context.Context, q GetPendingLoans) (PaginatedLoansView, error) {
	page := q.Page
	if page < 1 {
		page = 1
	}
	limit := q.Limit
	if limit < 1 {
		limit = 10
	} else if limit > 100 {
		limit = 100
	}
	offset := (page - 1) * limit

	loans, total, err := h.repo.GetPendingLoans(ctx, limit, offset)
	if err != nil {
		return PaginatedLoansView{}, err
	}

	items := make([]LoanView, 0, len(loans))
	for _, l := range loans {
		items = append(items, loanToView(l))
	}

	totalPages := 0
	if total > 0 {
		totalPages = int(math.Ceil(float64(total) / float64(limit)))
	}

	return PaginatedLoansView{
		Items:      items,
		Page:       page,
		Limit:      limit,
		Total:      total,
		TotalPages: totalPages,
	}, nil
}
