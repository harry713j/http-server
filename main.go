package main

import (
	"fmt"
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
	server := server.NewServer(server.Config{ListenAddr: port}, func(w *response.Writer, r *request.Request) {
		status := response.StatusOk
		body := respondOk()
		h := response.GetDefaultHeaders(0)

		switch r.RequestLine.RequestTarget {
		case "/yourproblem":
			status = response.StatusBadRequest
			body = respondBadRequest()
		case "/myproblem":
			status = response.StatusInternalServerError
			body = respondInternalServerErr()
		}

		h.Replace("Content-Length", fmt.Sprintf("%d", len(body)))
		h.Replace("Content-Type", "text/html")

		w.WriteStatusLine(status)
		w.WriteHeaders(h)
		w.WriteBody(body)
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

func respondOk() []byte {
	return []byte(`<html>
<head>
 <title>200 OK</title>
 </head>
 <body>
  <h1>Success!</h1>
  <p>Your request was an absolute banger.</p>
  </body>
</html>`)
}

func respondInternalServerErr() []byte {
	return []byte(`<html>
  <head>
   <title>500 Internal Server Error</title>
  </head>
  <body>
  <h1>Internal Server Error</h1>
  <p>Okay, you know what? This one is on me.</p>
  </body>
</html>`)
}

func respondBadRequest() []byte {
	return []byte(`<html>
  <head>
  <title>400 Bad Request</title>
 </head>
 <body>
 <h1>Bad Request</h1>
  <p>Your request honestly kinda sucked.</p>
 </body>
</html>`)
}

// !IMPORTANT
// RFC 9110: https://datatracker.ietf.org/doc/html/rfc9110
// RFC 9112: https://datatracker.ietf.org/doc/html/rfc9112
