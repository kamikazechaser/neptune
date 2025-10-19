package api

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"

	"github.com/kamikazechaser/neptune/internal/store"
	"github.com/kamikazechaser/neptune/internal/updater"
	"github.com/uptrace/bunrouter"
	"github.com/uptrace/bunrouter/extra/reqlog"
)

type (
	APIOpts struct {
		CallbackSecret string
		EnableMetrics  bool
		ListenAddress  string
		Logg           *slog.Logger
		Store          store.Store
		Updater        *updater.Updater
	}

	API struct {
		router  *bunrouter.Router
		store   store.Store
		server  *http.Server
		logg    *slog.Logger
		updater *updater.Updater
	}
)

const apiVersion = "/api/v1"

func New(o APIOpts) *API {
	api := &API{
		logg: o.Logg,
		router: bunrouter.New(
			bunrouter.WithNotFoundHandler(notFoundHandler),
			bunrouter.WithMethodNotAllowedHandler(methodNotAllowedHandler),
		),
		store:   o.Store,
		updater: o.Updater,
	}

	if o.EnableMetrics {
		api.router.GET("/metrics", metricsHandler)
	}

	api.router.WithGroup(apiVersion, func(g *bunrouter.Group) {
		// Add CORS middleware for public access
		g = g.Use(corsMiddleware)

		if os.Getenv("DEV") != "" {
			g = g.Use(reqlog.NewMiddleware())
		}

		g.POST(fmt.Sprintf("/callback/%s", o.CallbackSecret), api.callbackHandler)
		g.GET("/epoch/report", api.epochReportHandler)
	})

	api.server = &http.Server{
		Addr:    o.ListenAddress,
		Handler: api.router,
	}

	return api
}

func (a *API) Start() error {
	a.logg.Info("API server starting", "address", a.server.Addr)
	if err := a.server.ListenAndServe(); err != http.ErrServerClosed {
		return err
	}
	return nil
}

func (a *API) Stop(ctx context.Context) error {
	return a.server.Shutdown(ctx)
}
