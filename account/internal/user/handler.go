package user

import "log/slog"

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
