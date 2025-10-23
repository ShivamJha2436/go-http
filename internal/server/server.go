package server

import (
	"fmt"
	"net"
)

// Server struct holds the TCP listener and router
type Server struct {
	Addr   string
	Router *Router
}

// NewServer creates a new Server instance
func NewServer(addr string, router *Router) *Server {
	return &Server{
		Addr:   addr,
		Router: router,
	}
}

// Start begins listening and accepting connections
func (s *Server) Start() error {
	fmt.Println("🚀 Server starting on", s.Addr)
	listener, err := net.Listen("tcp", s.Addr)
	if err != nil {
		return err
	}
	defer listener.Close()

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("❌ Error accepting connection:", err)
			continue
		}
		fmt.Println("🟢 New connection from:", conn.RemoteAddr())

		// Handle connection concurrently
		go s.handleConnection(conn)
	}
}

// handleConnection reads request and sends response
func (s *Server) handleConnection(conn net.Conn) {
	defer conn.Close()

	// Parse HTTP request
	req, err := ReadRequest(conn)
	if err != nil {
		fmt.Println("🔴 Failed to read request:", err)
		return
	}
	fmt.Printf("📩 %s %s\n", req.Method, req.Path)

	// Find handler
	handler := s.Router.GetHandler(req.Path)
	if handler == nil {
		handler = NotFoundHandler
	}

	// Execute handler
	handler(conn, req)
}
