package jsonutil

import (
	"account/internal/token"
	"fmt"
	"log/slog"
	"net/http"
)

func errorResponse(w http.ResponseWriter, status int, message any) {
	_ = WriteJSON(w, status, Envelope{"err": message}, nil)
}

func ServerErrorResponse(w http.ResponseWriter, r *http.Request, err error, logger *slog.Logger) {
	logger.Error("error occurs", "err", err, "method", r.Method, "uri", r.RequestURI)
	message := "the server encountered a problem and could not process your request"
	errorResponse(w, http.StatusInternalServerError, message)
}

func NotFoundResponse(w http.ResponseWriter) {
	message := "not found"
	errorResponse(w, http.StatusBadRequest, message)
}

func BadRequestResponse(w http.ResponseWriter, err error) {
	errorResponse(w, http.StatusBadRequest, err.Error())
}

func FailedValidationResponse(w http.ResponseWriter, errors map[string]string) {
	errorResponse(w, http.StatusBadRequest, errors)
}

func InvalidTokenResponse(w http.ResponseWriter, scope token.Scope) {
	message := fmt.Sprintf("invalid %s token", scope)
	errorResponse(w, http.StatusNotFound, message)
}

func EditConflictResponse(w http.ResponseWriter) {
	message := "edit conflict"
	errorResponse(w, http.StatusConflict, message)
}
