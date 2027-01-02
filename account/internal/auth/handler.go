package auth

import (
	"account/internal/config"
	"account/internal/jsonutil"
	"account/internal/token"
	"account/internal/user"
	"account/internal/validator"
	"errors"
	"log/slog"
	"net/http"
)

type Handler struct {
	logger     *slog.Logger
	cfg        config.Config
	userStore  *user.Store
	tokenStore *token.Store
}

func NewHandler(
	logger *slog.Logger,
	cfg config.Config,
	userStore *user.Store,
	tokenStore *token.Store,
) *Handler {
	return &Handler{
		logger:     logger,
		cfg:        cfg,
		userStore:  userStore,
		tokenStore: tokenStore,
	}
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
		case errors.Is(err, user.ErrUserNotFound):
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
		case errors.Is(err, user.ErrUserNotFound):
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

func (h *Handler) getTokens(w http.ResponseWriter, r *http.Request, user *user.User) {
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
		case errors.Is(err, user.ErrUserNotFound):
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
