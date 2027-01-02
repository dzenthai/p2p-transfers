package user

import (
	"account/internal/background"
	"account/internal/config"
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
	cfg        config.Config
	mailer     *mailer.Mailer
	userStore  *Store
	tokenStore *token.Store
}

func NewHandler(
	logger *slog.Logger,
	wg *sync.WaitGroup,
	cfg config.Config,
	mailer *mailer.Mailer,
	userStore *Store,
	tokenStore *token.Store,
) *Handler {
	return &Handler{
		logger:     logger,
		wg:         wg,
		cfg:        cfg,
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

	v := validator.New()

	ValidateEmail(v, input.Email)
	ValidatePassword(v, input.PassPlaintext)

	if !v.Valid() {
		jsonutil.FailedValidationResponse(w, v.Errors)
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
			jsonutil.NotFoundResponse(w)
		default:
			jsonutil.ServerErrorResponse(w, r, err, h.logger)
		}
		return
	}

	if user.Verified {
		jsonutil.NotFoundResponse(w)
		return
	}

	h.sendVerificationEmail(*user)
}

func (h *Handler) Authenticate(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Email         string `json:"email"`
		PassPlaintext string `json:"password"`
	}

	err := jsonutil.ReadJSON(w, r, &input)
	if err != nil {
		jsonutil.BadRequestResponse(w, err)
		return
	}

	u, err := h.userStore.GetUserByEmail(r.Context(), input.Email)
	if err != nil {
		switch {
		case errors.Is(err, ErrUserNotFound):
			jsonutil.NotFoundResponse(w)
		default:
			jsonutil.ServerErrorResponse(w, r, err, h.logger)
		}
		return
	}

	if !u.Verified {
		jsonutil.NotFoundResponse(w)
		return
	}

	ok, err := u.Password.Matches(input.PassPlaintext)
	if err != nil {
		jsonutil.ServerErrorResponse(w, r, err, h.logger)
		return
	}
	if !ok {
		jsonutil.NotFoundResponse(w)
		return
	}

	h.getTokens(w, r, u)
}

func (h *Handler) RefreshToken(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Token string `json:"token"`
	}

	err := jsonutil.ReadJSON(w, r, &input)
	if err != nil {
		jsonutil.BadRequestResponse(w, err)
		return
	}

	u, err := h.userStore.GetUserByToken(r.Context(), input.Token, token.Refresh)
	if err != nil {
		switch {
		case errors.Is(err, ErrUserNotFound):
			jsonutil.InvalidTokenResponse(w, token.Refresh)
		default:
			jsonutil.ServerErrorResponse(w, r, err, h.logger)
		}
		return
	}

	err = h.tokenStore.DeleteTokenByTokenPlaintext(r.Context(), input.Token, token.Refresh)
	if err != nil {
		switch {
		case errors.Is(err, token.ErrNothingToDelete):
			jsonutil.BadRequestResponse(w, err)
		default:
			jsonutil.ServerErrorResponse(w, r, err, h.logger)
		}
		return
	}

	h.getTokens(w, r, u)
}

func (h *Handler) getTokens(w http.ResponseWriter, r *http.Request, user *User) {
	jwt, err := token.GenerateJWT(user.ID, h.cfg.JWTLifetime, h.cfg.JWTSecret)
	if err != nil {
		jsonutil.ServerErrorResponse(w, r, err, h.logger)
		return
	}

	refresh, err := token.NewRefresh(user.ID, h.cfg.RefreshLifetime)
	if err != nil {
		jsonutil.ServerErrorResponse(w, r, err, h.logger)
		return
	}

	err = h.tokenStore.CreateRefresh(r.Context(), refresh)
	if err != nil {
		jsonutil.ServerErrorResponse(w, r, err, h.logger)
		return
	}

	resp := jsonutil.Envelope{
		"access_token":  jwt,
		"refresh_token": refresh.Plaintext,
	}

	err = jsonutil.WriteJSON(w, http.StatusOK, resp, nil)
	if err != nil {
		jsonutil.ServerErrorResponse(w, r, err, h.logger)
	}
}

func (h *Handler) Revoke(w http.ResponseWriter, r *http.Request) {
	plaintext := r.Header.Get("Authorization")

	v := validator.New()

	token.ValidateRefreshToken(v, plaintext)

	if !v.Valid() {
		jsonutil.FailedValidationResponse(w, v.Errors)
		return
	}

	err := h.tokenStore.DeleteTokenByTokenPlaintext(r.Context(), plaintext, token.Refresh)
	if err != nil {
		switch {
		case errors.Is(err, token.ErrNothingToDelete):
			jsonutil.BadRequestResponse(w, err)
		default:
			jsonutil.ServerErrorResponse(w, r, err, h.logger)

		}
		return
	}

	w.WriteHeader(http.StatusOK)
}

func (h *Handler) RevokeAll(w http.ResponseWriter, r *http.Request) {
	plaintext := r.Header.Get("Authorization")

	v := validator.New()

	token.ValidateRefreshToken(v, plaintext)

	if !v.Valid() {
		jsonutil.FailedValidationResponse(w, v.Errors)
		return
	}

	u, err := h.userStore.GetUserByToken(r.Context(), plaintext, token.Refresh)
	if err != nil {
		switch {
		case errors.Is(err, ErrUserNotFound):
			jsonutil.NotFoundResponse(w)
		default:
			jsonutil.ServerErrorResponse(w, r, err, h.logger)
		}
		return
	}

	err = h.tokenStore.DeleteTokenByUserID(r.Context(), u.ID, token.Refresh)
	if err != nil {
		jsonutil.ServerErrorResponse(w, r, err, h.logger)
		return
	}

	w.WriteHeader(http.StatusOK)
}
