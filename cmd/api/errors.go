package main

import (
	"errors"
	"net/http"
	"runtime/debug"

	"addis-eats-api/internal/menu"
	"addis-eats-api/internal/order"
	"addis-eats-api/internal/validator"
)

func (app *application) serverError(w http.ResponseWriter, r *http.Request, err error) {
	app.loggerFor(r).Error(
		"server error",
		"err", err.Error(),
		"method", r.Method,
		"path", r.URL.Path,
		"trace", string(debug.Stack()),
	)
	writeJSON(w, http.StatusInternalServerError, envelope{
		"error": map[string]any{
			"message":    "internal error",
			"request_id": requestIDFrom(r),
		},
	})
}

func (app *application) failedValidation(w http.ResponseWriter, r *http.Request, fields map[string]string) {
	app.loggerFor(r).Info("validation failed", "fields", fields)
	writeJSON(w, http.StatusUnprocessableEntity, envelope{
		"error": map[string]any{
			"message":    "the request was not valid",
			"fields":     fields,
			"request_id": requestIDFrom(r),
		},
	})
}

func (app *application) conflict(w http.ResponseWriter, message string) {
	writeError(w, http.StatusConflict, message)
}

func (app *application) handleError(w http.ResponseWriter, r *http.Request, err error) {
	var validationErr *validator.Error
	switch {
	case errors.As(err, &validationErr):
		app.failedValidation(w, r, validationErr.Fields)
	case errors.Is(err, menu.ErrNotFound), errors.Is(err, order.ErrNotFound):
		app.loggerFor(r).Info("resource not found", "path", r.URL.Path)
		writeJSON(w, http.StatusNotFound, envelope{"error": map[string]any{
			"message": "resource not found", "request_id": requestIDFrom(r),
		}})
	case errors.Is(err, order.ErrIllegalTransition):
		app.loggerFor(r).Info("illegal state transition", "err", err.Error())
		writeJSON(w, http.StatusConflict, envelope{"error": map[string]any{
			"message": err.Error(), "request_id": requestIDFrom(r),
		}})
	case errors.Is(err, order.ErrInvalidOrder), errors.Is(err, order.ErrEmptyOrder):
		app.badRequest(w, err.Error())
	default:
		app.serverError(w, r, err)
	}
}

func (app *application) invalidCredentials(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusUnauthorized, envelope{"error": map[string]any{
		"message": "invalid credentials", "request_id": requestIDFrom(r),
	}})
}

func (app *application) invalidToken(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("WWW-Authenticate", `Bearer realm="addis-eats-api"`)
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusUnauthorized, envelope{"error": map[string]any{
		"message": "invalid or missing authentication token", "request_id": requestIDFrom(r),
	}})
}

func (app *application) forbidden(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusForbidden, envelope{"error": map[string]any{
		"message": "you do not have permission to perform this action", "request_id": requestIDFrom(r),
	}})
}
