# Progress

1. Authorize GetLoanByUuid: role check added in ports/http.go (officers scoped to own loan via claims.AccountUUID == view.OfficerUUID, credit_analyst/supervisor unrestricted, unknown roles denied); added errors.ErrorTypeNotFound + httperr.NotFound so denied/missing loans both return 404 via loan.ErrLoanNotFound. In-memory repo only, no DB touched.
