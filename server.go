package main

import (
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"strings"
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
	//
	lines := s.getLines(conn)

	for line := range lines {
		fmt.Printf("%s\n", line)
	}
}

func (s *Server) getLines(rc io.ReadCloser) <-chan string {
	lineCh := make(chan string)

	go func(lineCh chan<- string) {
		defer rc.Close()

		buf := make([]byte, 8)
		line := ""
		for {
			n, err := rc.Read(buf)
			if err != nil {
				if errors.Is(err, io.EOF) {
					break
				}

				slog.Error("rc reading error", "err", err)
				continue
			}

			line += string(buf[:n])
			idx := strings.Index(line, "\n")

			if idx != -1 {
				lineCh <- line[:idx]
				line = line[idx+1:]
			}

		}

		lineCh <- line
		close(lineCh)
	}(lineCh)

	return lineCh
}
