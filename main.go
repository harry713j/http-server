package main

import (
	"io"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/harry713j/http-server-go/request"
	"github.com/harry713j/http-server-go/response"
	"github.com/harry713j/http-server-go/server"
)

func main() {
	port := ":8080"
	server := server.NewServer(server.Config{ListenAddr: port}, func(w io.Writer, r *request.Request) *server.HandlerError {
		switch r.RequestLine.RequestTarget {
		case "/yourproblem":
			return &server.HandlerError{
				StatusCode: response.StatusBadRequest,
				Message:    "Your problem is not my problem\n",
			}

		case "/myproblem":
			return &server.HandlerError{
				StatusCode: response.StatusInternalServerError,
				Message:    "Woopsie, my bad\n",
			}

		}

		return &server.HandlerError{
			StatusCode: response.StatusOk,
			Message:    "All good, frfr\n",
		}

	})

	if err := server.Listen(); err != nil {
		slog.Error("server error", "err", err)
	}

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	<-sigCh

	server.Close()
	slog.Info("Server gracefully stopped")
}

// !IMPORTANT
// RFC 9110: https://datatracker.ietf.org/doc/html/rfc9110
// RFC 9112: https://datatracker.ietf.org/doc/html/rfc9112
