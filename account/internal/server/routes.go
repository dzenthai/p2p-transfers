package server

import "net/http"

func (s *Server) routes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /v1/users/register", s.userHandler.Register)
	mux.HandleFunc("POST /v1/users/verify", s.userHandler.Verify)
	mux.HandleFunc("POST /v1/users/verify/resend", s.userHandler.ResendVerification)

	mux.HandleFunc("POST /v1/auth", s.authHandler.Authenticate)
	mux.HandleFunc("POST /v1/auth/refresh", s.authHandler.RefreshToken)

	mux.HandleFunc("DELETE /v1/auth/revoke-all", s.authHandler.RevokeAll)
	mux.HandleFunc("DELETE /v1/auth/revoke", s.authHandler.Revoke)

	return mux
}
