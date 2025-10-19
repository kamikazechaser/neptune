package api

import (
	"net/http"
	"strconv"

	"github.com/kamikazechaser/common/httputil"
	"github.com/uptrace/bunrouter"
)

func (a *API) epochReportHandler(w http.ResponseWriter, req bunrouter.Request) error {
	ctx := req.Context()

	tx, err := a.store.BeginTx(ctx)
	if err != nil {
		a.logg.Error("failed to begin transaction", "error", err)
		return httputil.JSON(w, http.StatusInternalServerError, ErrResponse{
			Ok:          false,
			Description: "Internal server error",
		})
	}
	defer tx.Rollback(ctx)

	currentEpoch, err := a.store.GetCurrentEpoch(ctx, tx)
	var currentEpochNumber int
	if err != nil {
		a.logg.Warn("no current epoch found", "error", err)
		currentEpochNumber = 0
	} else {
		currentEpochNumber = int(currentEpoch.EpochNumber)
	}

	var epochNumber int
	epochParam := req.URL.Query().Get("epoch")

	if epochParam == "" {
		lastEpoch, err := a.store.GetLastAvailableEpochNumber(ctx, tx)
		if err != nil {
			a.logg.Error("failed to get last available epoch", "error", err)
			return handlePostgresError(w, err)
		}
		if lastEpoch == 0 {
			return httputil.JSON(w, http.StatusNotFound, ErrResponse{
				Ok:          false,
				Description: "No completed epochs found",
			})
		}
		epochNumber = lastEpoch
	} else {
		parsedEpoch, err := strconv.Atoi(epochParam)
		if err != nil || parsedEpoch < 0 {
			return httputil.JSON(w, http.StatusBadRequest, ErrResponse{
				Ok:          false,
				Description: "Invalid epoch parameter",
			})
		}
		epochNumber = parsedEpoch
	}

	reports, err := a.store.GetEpochReport(ctx, tx, epochNumber)
	if err != nil {
		a.logg.Error("failed to get epoch report", "error", err, "epoch", epochNumber)
		return handlePostgresError(w, err)
	}

	if len(reports) == 0 {
		return httputil.JSON(w, http.StatusNotFound, ErrResponse{
			Ok:          false,
			Description: "Epoch report not found",
		})
	}

	validators := make([]ValidatorReportData, len(reports))
	for i, report := range reports {
		validators[i] = ValidatorReportData{
			Name:             report.Name,
			Address:          report.Address,
			RPCURL:           report.URL,
			UptimePercentage: report.UptimePercentage,
		}
	}

	return httputil.JSON(w, http.StatusOK, OKResponse{
		Ok:          true,
		Description: "Epoch report retrieved successfully",
		Result: map[string]any{
			"currentEpoch": currentEpochNumber,
			"epoch":        epochNumber,
			"validators":   validators,
		},
	})
}
