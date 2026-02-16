package api

import (
	"fmt"
	"net/http"
)

// Server HTTP сервер
type Server struct {
	handler *Handler
	addr    string
}

// NewServer создаёт HTTP сервер
func NewServer(handler *Handler, host string, port int) *Server {
	return &Server{
		handler: handler,
		addr:   fmt.Sprintf("%s:%d", host, port),
	}
}

// Start запускает сервер
func (s *Server) Start() error {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/unit_guids", s.handler.GetUnitGUIDs)
	mux.HandleFunc("GET /api/unit_guids/{guid}/messages", s.handler.GetMessagesByUnitGUID)

	return http.ListenAndServe(s.addr, mux)
}
