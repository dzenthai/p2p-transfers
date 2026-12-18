package user

import (
	"account/internal/jsonutil"
	"account/internal/validator"
	"errors"
	"log/slog"
	"net/http"
)

type Handler struct {
	logger    *slog.Logger
	userStore *Store
}

func NewHandler(logger *slog.Logger, userStore *Store) *Handler {
	return &Handler{
		logger:    logger,
		userStore: userStore,
	}
}

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Email         string `json:"email"`
		PassPlaintext string `json:"passPlaintext"`
	}

	err := jsonutil.ReadJSON(w, r, &input)
	if err != nil {
		jsonutil.ServerErrorResponse(w, r, err, h.logger)
		return
	}

	u := User{
		Email: input.Email,
	}

	v := validator.New()

	ValidateUser(v, u)

	if !v.Valid() {
		jsonutil.FailedValidationResponse(w, v.Errors)
		return
	}

	err = u.Password.Set(input.PassPlaintext)
	if err != nil {
		jsonutil.ServerErrorResponse(w, r, err, h.logger)
		return
	}

	switch err = h.userStore.Insert(&u); {
	case errors.Is(err, ErrDuplicateEmail):
		jsonutil.BadRequestResponse(w, err)
		return
	default:
		jsonutil.ServerErrorResponse(w, r, err, h.logger)
		return
	}
}
