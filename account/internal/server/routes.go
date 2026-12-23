package server

import "net/http"

func (s *Server) routes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/users/register", s.userHandler.Register)

	return mux
}
