package main

import (
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/harry713j/http-server-go/server"
)

func main() {
	port := ":8080"
	server := server.NewServer(server.Config{ListenAddr: port})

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
