package httputil

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5/middleware"
)

type APIError struct {
	Status  int    `json:"-"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (e *APIError) Error() string { return e.Message }

func NewError(status int, code, message string) *APIError {
	return &APIError{Status: status, Code: code, Message: message}
}

var (
	ErrBadRequest      = NewError(http.StatusBadRequest, "bad_request", "invalid request")
	ErrUnauthorized    = NewError(http.StatusUnauthorized, "unauthorized", "unauthorized")
	ErrForbidden       = NewError(http.StatusForbidden, "forbidden", "forbidden")
	ErrNotFound        = NewError(http.StatusNotFound, "not_found", "not found")
	ErrInternal        = NewError(http.StatusInternalServerError, "internal", "internal error")
	ErrConflict        = NewError(http.StatusConflict, "conflict", "conflict")
	ErrUnprocessable   = NewError(http.StatusUnprocessableEntity, "unprocessable", "unprocessable entity")
)

func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if v == nil {
		return
	}
	_ = json.NewEncoder(w).Encode(v)
}

func WriteError(w http.ResponseWriter, err error) {
	if apiErr, ok := err.(*APIError); ok {
		WriteJSON(w, apiErr.Status, map[string]any{"error": apiErr})
		return
	}
	WriteJSON(w, http.StatusInternalServerError, map[string]any{
		"error": map[string]string{"code": "internal", "message": err.Error()},
	})
}

func ReadJSON(r *http.Request, dst any) error {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return ErrBadRequest
	}
	return nil
}

func RequestID(r *http.Request) string {
	return middleware.GetReqID(r.Context())
}
