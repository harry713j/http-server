package server

import (
	"errors"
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

	go s.acceptConnection()
	return nil
}

// close the server
func (s *Server) Close() error {
	return s.listener.Close()
}

// accept connection from client
func (s *Server) acceptConnection() error {
	slog.Info("Server is running", "Addr", s.ListenAddr)

	// listen for client connection
	for {
		conn, err := s.listener.Accept() // Accept() blocks
		if err != nil {
			if errors.Is(err, net.ErrClosed) {
				slog.Info("listener closed, stopping accept loop")
				return nil
			}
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

	defer conn.Close()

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

	// write response to that connection
	respLine := "HTTP/1.1 200 OK\r\n"
	respHeader := "Content-Type: text/plain\r\nContent-Length: 12\r\n\r\n"
	respBody := []byte("Hello World!")

	// write response line
	if _, err := fmt.Fprint(conn, respLine); err != nil {
		slog.Error("failed to write response line", "addr", conn.RemoteAddr(), "err", err)
		return
	}

	// write headers
	if _, err := fmt.Fprint(conn, respHeader); err != nil {
		slog.Error("failed to write response headers", "addr", conn.RemoteAddr(), "err", err)
		return
	}

	if _, err := conn.Write([]byte(respBody)); err != nil {
		slog.Error("failed to write response body", "addr", conn.RemoteAddr(), "err", err)
	}
}
