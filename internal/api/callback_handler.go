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

		if err := a.updater.CompleteEpochProcess(ctx); err != nil {
			a.logg.Error("failed to complete epoch process in async handler", "error", err)
			return
		}

		a.logg.Info("epoch process completed successfully")
	}()

	return nil
}
