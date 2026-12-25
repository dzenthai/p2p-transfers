package user

import (
	"account/internal/background"
	"account/internal/jsonutil"
	"account/internal/mailer"
	"account/internal/token"
	"account/internal/validator"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"sync"
	"time"
)

type Handler struct {
	logger     *slog.Logger
	wg         *sync.WaitGroup
	mailer     *mailer.Mailer
	userStore  *Store
	tokenStore *token.Store
}

func NewHandler(
	logger *slog.Logger,
	wg *sync.WaitGroup,
	mailer *mailer.Mailer,
	userStore *Store,
	tokenStore *token.Store,
) *Handler {
	return &Handler{
		logger:     logger,
		wg:         wg,
		mailer:     mailer,
		userStore:  userStore,
		tokenStore: tokenStore,
	}
}

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Email         string `json:"email"`
		PassPlaintext string `json:"password"`
	}

	err := jsonutil.ReadJSON(w, r, &input)
	if err != nil {
		jsonutil.BadRequestResponse(w, err)
		return
	}

	u := User{
		Email: input.Email,
	}

	err = u.Password.Set(input.PassPlaintext)
	if err != nil {
		jsonutil.ServerErrorResponse(w, r, err, h.logger)
		return
	}

	v := validator.New()

	ValidateUser(v, u)

	if !v.Valid() {
		jsonutil.FailedValidationResponse(w, v.Errors)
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

	h.sendVerificationEmail(u)

	err = jsonutil.WriteJSON(w, http.StatusAccepted, jsonutil.Envelope{"message": "check your email to complete registration"}, nil)
	if err != nil {
		jsonutil.ServerErrorResponse(w, r, err, h.logger)
	}
}

func (h *Handler) sendVerificationEmail(user User) {
	background.Run(h.wg, h.logger, func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		vry, err := token.NewVerification(user.ID, 5*time.Minute)
		if err != nil {
			h.logger.Error("failed to create verification token", "err", err)
			return
		}

		err = h.tokenStore.CreateVerification(ctx, vry)
		if err != nil {
			h.logger.Error("failed to save verification token", "err", err)
			return
		}

		err = h.mailer.SendVerification(user.Email, vry.Plaintext)
		if err != nil {
			h.logger.Error("failed to send verification email", "err", err)
			return
		}
	})
}

func (h *Handler) Verify(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Code string `json:"code"`
	}

	scope := token.Verification

	err := jsonutil.ReadJSON(w, r, &input)
	if err != nil {
		jsonutil.BadRequestResponse(w, err)
		return
	}

	user, err := h.userStore.GetUserByToken(r.Context(), input.Code, scope)
	if err != nil {
		switch {
		case errors.Is(err, ErrUserNotFound):
			jsonutil.InvalidTokenResponse(w, scope)
		default:
			jsonutil.ServerErrorResponse(w, r, err, h.logger)
		}
		return
	}

	user.Verified = true

	err = h.userStore.Update(r.Context(), user)
	if err != nil {
		switch {
		case errors.Is(err, ErrDuplicateEmail):
			jsonutil.BadRequestResponse(w, err)
		case errors.Is(err, ErrEditConflict):
			jsonutil.EditConflictResponse(w)
		default:
			jsonutil.ServerErrorResponse(w, r, err, h.logger)
		}
		return
	}

	err = h.tokenStore.DeleteTokenByUserID(r.Context(), user.ID, scope)
	if err != nil {
		jsonutil.ServerErrorResponse(w, r, err, h.logger)
		return
	}

	err = jsonutil.WriteJSON(w, http.StatusOK, user, nil)
	if err != nil {
		jsonutil.ServerErrorResponse(w, r, err, h.logger)
	}
}

func (h *Handler) ResendVerification(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Email string `json:"email"`
	}

	err := jsonutil.ReadJSON(w, r, &input)
	if err != nil {
		jsonutil.ServerErrorResponse(w, r, err, h.logger)
		return
	}

	user, err := h.userStore.GetUserByEmail(r.Context(), input.Email)
	if err != nil {
		switch {
		case errors.Is(err, ErrUserNotFound):

		default:
			jsonutil.ServerErrorResponse(w, r, err, h.logger)
		}
		return
	}

	if user.Verified {

	}

	err = h.tokenStore.DeleteTokenByUserID(r.Context(), user.ID, token.Verification)
	if err != nil {
		jsonutil.ServerErrorResponse(w, r, err, h.logger)
		return
	}

	h.sendVerificationEmail(*user)
}
