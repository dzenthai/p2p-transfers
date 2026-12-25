package server

import "net/http"

func (s *Server) routes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/users/register", s.userHandler.Register)
	mux.HandleFunc("/users/verify", s.userHandler.Verify)
	mux.HandleFunc("/users/verify/resend", s.userHandler.ResendVerification)

	return mux
}
