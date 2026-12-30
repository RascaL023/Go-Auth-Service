package helper

import (
	"encoding/json"
	"errors"
	"go-auth-service/internal/domain"
	appHttp "go-auth-service/internal/transport/http"
	"math"

	"net/http"
	"time"
)

type envelope struct {
	Success   bool         `json:"isSuccess"`
	Message   string       `json:"message"`
	Data      any          `json:"data,omitempty"`
	Errors    any          `json:"errors,omitempty"`
	ErrorCode string       `json:"errorCode,omitempty"`
	Meta      responseMeta `json:"meta"`
}

type responseMeta struct {
	Pagination *paginationMeta `json:"pagination,omitempty"`
	Timestamp  string          `json:"timestamp"`
}

type paginationMeta struct {
	CurrentPage int  `json:"currentPage"`
	PerPage     int  `json:"perPage"`
	TotalItems  int  `json:"totalItems"`
	TotalPages  int  `json:"totalPages"`
	HasNextPage bool `json:"hasNextPage"`
	HasPrevPage bool `json:"hasPrevPage"`
}

func RespondSuccess(w http.ResponseWriter, status int, message string, data any) {
	writeSuccess(w, status, message, data)
}

func RespondSuccessNoContent(w http.ResponseWriter) {
	writeResponseJSON(w, http.StatusNoContent, envelope{})
}

func RespondError(w http.ResponseWriter, err error) {
	switch {

	// Handler/controller error
	case errors.Is(err, appHttp.ErrBadParam):
		writeError(w, http.StatusBadRequest, err.Error(), "BAD_REQUEST")
	case errors.Is(err, appHttp.ErrBadJSONBody):
		writeError(w, http.StatusBadRequest, err.Error(), "BAD_REQUEST")
	case errors.Is(err, appHttp.ErrPayloadTooLarge):
		writeError(w, http.StatusRequestEntityTooLarge, err.Error(), "PAYLOAD_TOO_LARGE")
	case errors.Is(err, appHttp.ErrMethodNotAllowed):
		writeError(w, http.StatusMethodNotAllowed, err.Error(), "METHOD_NOT_ALLOWED")

	// Domain/app error
	case errors.Is(err, domain.ErrInvalid):
		fields, ok := domain.ValidationFields(err)
		if !ok {
			fields = []domain.FieldError{{Field: "request", Message: "Request is invalid"}}
		}
		writeValidationError(w, http.StatusBadRequest, "Validation failed", toHTTPFieldErrors(fields))
	case errors.Is(err, domain.ErrConflict):
		writeError(w, http.StatusConflict, err.Error(), "CONFLICT")
	case errors.Is(err, domain.ErrNotFound):
		writeError(w, http.StatusNotFound, err.Error(), "NOT_FOUND")
	case errors.Is(err, domain.ErrDuplicate):
		writeError(w, http.StatusConflict, err.Error(), "DUPLICATE_ENTRY")

	default:
		writeError(w, http.StatusInternalServerError, "Internal server error", "INTERNAL_SERVER_ERROR")
	}
}

// toHTTPFieldErrors maps domain field errors to the wire representation. The
// json tags live on the transport type only, so the domain stays serialization
// free.
func toHTTPFieldErrors(fields []domain.FieldError) []appHttp.FieldError {
	if fields == nil {
		return nil
	}

	mapped := make([]appHttp.FieldError, len(fields))
	for i, field := range fields {
		mapped[i] = appHttp.FieldError{Field: field.Field, Message: field.Message}
	}

	return mapped
}

func writeSuccess(w http.ResponseWriter, status int, message string, data any) {
	writeResponseJSON(w, status, envelope{
		Success: true,
		Message: message,
		Data:    data,
		Meta:    newMeta(nil),
	})
}

func writePaginated(w http.ResponseWriter, status int, message string, data any, page, size, total int) {
	writeResponseJSON(w, status, envelope{
		Success: true,
		Message: message,
		Data:    data,
		Meta:    newMeta(newPaginationMeta(page, size, total)),
	})
}

func writeValidationError(w http.ResponseWriter, status int, message string, errors any) {
	writeResponseJSON(w, status, envelope{
		Success:   false,
		Message:   message,
		Errors:    errors,
		ErrorCode: "VALIDATION_ERROR",
		Meta:      newMeta(nil),
	})
}

func writeError(w http.ResponseWriter, status int, message, errorCode string) {
	writeResponseJSON(w, status, envelope{
		Success:   false,
		Message:   message,
		ErrorCode: errorCode,
		Meta:      newMeta(nil),
	})
}

func writeResponseJSON(w http.ResponseWriter, status int, response envelope) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if status != http.StatusNoContent {
		_ = json.NewEncoder(w).Encode(response)
	}
}

func newMeta(pagination *paginationMeta) responseMeta {
	return responseMeta{
		Pagination: pagination,
		Timestamp:  time.Now().UTC().Format(time.RFC3339),
	}
}

func newPaginationMeta(page, size, total int) *paginationMeta {
	totalPages := int(math.Ceil(float64(total) / float64(size)))
	if total == 0 {
		totalPages = 0
	}

	return &paginationMeta{
		CurrentPage: page,
		PerPage:     size,
		TotalItems:  total,
		TotalPages:  totalPages,
		HasNextPage: page < totalPages,
		HasPrevPage: page > 1,
	}
}
