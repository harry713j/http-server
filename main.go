package main

import (
	"crypto/sha256"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/harry713j/http-server-go/headers"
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

		path := r.RequestLine.RequestTarget

		switch {
		case path == "/yourproblem":
			status = response.StatusBadRequest
			body = respondBadRequest()
		case path == "/myproblem":
			status = response.StatusInternalServerError
			body = respondInternalServerErr()
		case strings.HasPrefix(path, "/video"):
			file, err := os.ReadFile("./assets/vim.mp4")
			if err != nil {
				status = response.StatusInternalServerError
				body = respondInternalServerErr()
				break
			}

			h.Replace("Content-Length", fmt.Sprintf("%d", len(file)))
			h.Replace("Content-Type", "video/mp4")

			w.WriteStatusLine(response.StatusOk)
			w.WriteHeaders(h)
			w.WriteBody(file)

		case strings.HasPrefix(path, "/httpbin"):
			target := r.RequestLine.RequestTarget

			resp, err := http.Get("https://httpbin.org/" + target[len("/httpbin/"):])
			if err != nil {
				status = response.StatusInternalServerError
				body = respondInternalServerErr()
				break
			}

			defer resp.Body.Close()

			w.WriteStatusLine(status)
			h.Remove("Content-Length")
			h.Replace("Content-Type", "text/plane")
			h.Replace("Transfer-Encoding", "chunked")
			h.Add("Trailer", "X-Content-SHA256")
			h.Add("Trailer", "X-Content-Length")
			w.WriteHeaders(h)

			fullBody := []byte{}
			// write chunked body
			for {
				data := make([]byte, 32)
				n, err := resp.Body.Read(data)
				if err != nil {
					status = response.StatusInternalServerError
					body = respondInternalServerErr()
					break
				}

				w.WriteChunkedBody(data[:n])
				fullBody = append(fullBody, data[:n]...)
			}

			w.WriteChunkedBodyDone()

			hash := sha256.Sum256(fullBody)
			out := fmt.Sprintf("%x", hash)
			length := fmt.Sprintf("%d", len(fullBody))

			trailers := headers.NewHeaders()
			trailers.Add("X-Content-SHA256", out)
			trailers.Add("X-Content-Length", length)

			// write trailer
			w.WriteTrailers(trailers)

			w.WriteBody([]byte("\r\n"))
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
