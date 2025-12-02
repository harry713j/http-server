package server

import (
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"

	"github.com/harry713j/http-server-go/request"
	"github.com/harry713j/http-server-go/response"
)

type HandlerError struct {
	StatusCode response.StatusCode
	Message    string
}

type Handler func(w *response.Writer, r *request.Request)

const defaultListeningAddr = ":8080"

type Config struct {
	ListenAddr string
}

type Server struct {
	Config
	listener net.Listener
	handler  Handler
}

// constructor
func NewServer(cfg Config, handler Handler) *Server {
	if len(cfg.ListenAddr) == 0 {
		cfg.ListenAddr = defaultListeningAddr
	}

	return &Server{
		Config:  cfg,
		handler: handler,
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
		conn, err := s.listener.Accept() // Accept() is blocking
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

	respWriter := response.NewWriter(conn)

	s.handler(respWriter, r)

	// w := bytes.NewBuffer([]byte{})

	// if hErr := s.handler(w, r); hErr != nil {
	// 	if err := hErr.WriteErr(conn); err != nil {
	// 		slog.Error("error writing handler error", "err", err)
	// 	}

	// 	return
	// }

	// // write response to that connection
	// statusCode := response.StatusOk
	// respBody := w.Bytes()
	// // write response line
	// if err := response.WriteStatusLine(conn, statusCode); err != nil {
	// 	slog.Error("failed to write response line", "addr", conn.RemoteAddr(), "err", err)
	// 	return
	// }
	// // write headers
	// headers := response.GetDefaultHeaders(len(respBody))
	// if err := response.WriteHeaders(conn, headers); err != nil {
	// 	slog.Error("failed to write response headers", "addr", conn.RemoteAddr(), "err", err)
	// 	return
	// }

	// if _, err := conn.Write(respBody); err != nil {
	// 	slog.Error("failed to write response body", "addr", conn.RemoteAddr(), "err", err)
	// }
}

func (h HandlerError) WriteErr(w io.Writer) error {
	body := []byte(h.Message)
	headers := response.GetDefaultHeaders(len(body))

	// write status line
	if err := response.WriteStatusLine(w, h.StatusCode); err != nil {
		return err
	}

	if err := response.WriteHeaders(w, headers); err != nil {
		return err
	}

	// write response body
	if _, err := w.Write(body); err != nil {
		return err
	}

	return nil
}
