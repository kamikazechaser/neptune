package api

import (
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/kamikazechaser/common/httputil"
	"github.com/uptrace/bunrouter"
)

func corsMiddleware(next bunrouter.HandlerFunc) bunrouter.HandlerFunc {
	return func(w http.ResponseWriter, req bunrouter.Request) error {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		w.Header().Set("Access-Control-Max-Age", "3600")

		if req.Method == "OPTIONS" {
			w.WriteHeader(http.StatusNoContent)
			return nil
		}

		return next(w, req)
	}
}

func notFoundHandler(w http.ResponseWriter, _ bunrouter.Request) error {
	return httputil.JSON(w, http.StatusNotFound, ErrResponse{
		Ok:          false,
		Description: "Not found",
	})
}

func methodNotAllowedHandler(w http.ResponseWriter, _ bunrouter.Request) error {
	return httputil.JSON(w, http.StatusMethodNotAllowed, ErrResponse{
		Ok:          false,
		Description: "Method not allowed",
	})
}

func handlePostgresError(w http.ResponseWriter, err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return httputil.JSON(w, http.StatusNotFound, ErrResponse{
			Ok:          false,
			Description: "Record(s) not found",
		})
	}
	return httputil.JSON(w, http.StatusInternalServerError, ErrResponse{
		Ok:          false,
		Description: "Database error",
	})
}
