package httpserver

import (
	"log"
	"net/http"
)

var defaultURL string = "0.0.0.0:"

type Config struct {
	Port string `default:"9999"`
}

type Server struct {
	server *http.Server
}

func New(handler http.Handler, c Config) *Server {
	s := &http.Server{
		Handler: handler,
		Addr:    defaultURL + c.Port,
	}
	return &Server{
		server: s,
	}
}

func (s *Server) Run() {
	err := s.server.ListenAndServe()
	if err != nil {
		log.Fatalf("Server start error: %s", err)
	}
}
