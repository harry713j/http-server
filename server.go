package main

import (
	"fmt"
	"log/slog"
	"net"

	"github.com/harry713j/http-server-go/request"
)

const defaultListeningAddr = ":8080"

type Config struct {
	ListenAddr string
}

type Server struct {
	Config
	listener net.Listener
}

// constructor
func NewServer(cfg Config) *Server {
	if len(cfg.ListenAddr) == 0 {
		cfg.ListenAddr = defaultListeningAddr
	}

	return &Server{
		Config: cfg,
	}
}

// Listen on port
func (s *Server) Listen() error {
	ln, err := net.Listen("tcp", s.ListenAddr)
	if err != nil {
		return err
	}

	s.listener = ln

	return s.acceptConnection()
}

// accept connection from client
func (s *Server) acceptConnection() error {
	slog.Info("server is running", "addr", s.ListenAddr)

	// listen for client connection
	for {
		conn, err := s.listener.Accept()
		if err != nil {
			// log it
			slog.Error("accept connection err", "err", err)
			continue
		}

		// connection established, log it
		slog.Info("connection successful", "addr", conn.RemoteAddr())
		go s.handleConnection(conn)
	}
}

func (s *Server) handleConnection(conn net.Conn) {
	r, err := request.RequestParser(conn)
	if err != nil {
		slog.Error("failed to parse the request", "err", err)
		return
	}

	fmt.Printf("Request Line:\n- Method: %s\n- Target: %s\n- Version: %s\n",
		r.RequestLine.Method, r.RequestLine.RequestTarget, r.RequestLine.HttpVersion)

	fmt.Println("Headers:")
	r.Headers.ForEach(func(k, v string) {
		fmt.Printf("- %s: %s\n", k, v)
	})
	fmt.Printf("Body:\n%s\n", r.Body)
}
