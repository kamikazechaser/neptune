package api

import (
	"context"
	"net/http"

	"github.com/kamikazechaser/common/httputil"
	"github.com/uptrace/bunrouter"
)

func (a *API) callbackHandler(w http.ResponseWriter, req bunrouter.Request) error {
	if err := httputil.JSON(w, http.StatusOK, OKResponse{
		Ok:          true,
		Description: "Callback received",
	}); err != nil {
		return err
	}

	go func() {
		ctx := context.Background()

		collected, err := a.updater.ProcessEpochUpdate(ctx)
		if err != nil {
			a.logg.Error("webhook epoch update failed", "error", err)
			return
		}

		if collected {
			a.logg.Info("webhook epoch update completed successfully")
		} else {
			a.logg.Info("webhook received but epoch already processed")
		}
	}()

	return nil
}
