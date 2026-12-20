package user

import (
	"account/internal/jsonutil"
	"account/internal/mailer"
	"account/internal/validator"
	"errors"
	"log/slog"
	"net/http"
)

type Handler struct {
	logger    *slog.Logger
	mailer    *mailer.Mailer
	userStore *Store
}

func NewHandler(
	logger *slog.Logger,
	mailer *mailer.Mailer,
	userStore *Store,
) *Handler {
	return &Handler{
		logger:    logger,
		mailer:    mailer,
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

	err = h.userStore.Insert(&u)
	if err != nil {
		switch {
		case errors.Is(err, ErrDuplicateEmail):
			jsonutil.BadRequestResponse(w, err)
		default:
			jsonutil.ServerErrorResponse(w, r, err, h.logger)
		}
		return
	}

	go func() {
		err = h.mailer.SendVerification(u.Email, "")
		if err != nil {
			return
		}
	}()

	err = jsonutil.WriteJSON(w, http.StatusAccepted, jsonutil.Envelope{"message": "check your email to complete registration"}, nil)
	if err != nil {
		jsonutil.ServerErrorResponse(w, r, err, h.logger)
	}
}
