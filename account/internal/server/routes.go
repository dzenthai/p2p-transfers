package server

import "net/http"

func (s *Server) routes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /v1/users/register", s.userHandler.Register)
	mux.HandleFunc("POST /v1/users/verify", s.userHandler.Verify)
	mux.HandleFunc("POST /v1/users/verify/resend", s.userHandler.ResendVerification)

	mux.HandleFunc("POST /v1/auth", s.userHandler.Authenticate)
	mux.HandleFunc("POST /v1/auth/refresh", s.userHandler.RefreshToken)

	return mux
}
