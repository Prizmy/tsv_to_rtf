package api

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

// Server HTTP сервер
type Server struct {
	handler *Handler
	addr    string
	server  *http.Server
}

// NewServer создаёт HTTP сервер
func NewServer(handler *Handler, host string, port int) *Server {
	addr := fmt.Sprintf("%s:%d", host, port)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/unit_guids", handler.GetUnitGUIDs)
	mux.HandleFunc("GET /api/unit_guids/{guid}/messages", handler.GetMessagesByUnitGUID)

	return &Server{
		handler: handler,
		addr:    addr,
		server: &http.Server{
			Addr:    addr,
			Handler: mux,
		},
	}
}

// Start запускает сервер
func (s *Server) Start() error {
	return s.server.ListenAndServe()
}

// Shutdown gracefully останавливает сервер
func (s *Server) Shutdown(ctx context.Context) error {
	return s.server.Shutdown(ctx)
}

// ShutdownWithTimeout останавливает сервер с таймаутом
func (s *Server) ShutdownWithTimeout(timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	return s.server.Shutdown(ctx)
}
