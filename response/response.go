package response

import (
	"fmt"
	"io"
	"log/slog"

	"github.com/harry713j/http-server-go/headers"
)

type StatusCode int

const (
	StatusOk                  StatusCode = 200
	StatusBadRequest          StatusCode = 400
	StatusNotFound            StatusCode = 404
	StatusInternalServerError StatusCode = 500
)

func WriteStatusLine(w io.Writer, statusCode StatusCode) error {
	var reason string
	switch statusCode {
	case StatusOk:
		reason = "OK"
	case StatusBadRequest:
		reason = "Bad Request"
	case StatusNotFound:
		reason = "Not Found"
	case StatusInternalServerError:
		reason = "Internal Server Error"
	default:
		reason = ""
	}

	if _, err := fmt.Fprintf(w, "HTTP/1.1 %d %s\r\n", statusCode, reason); err != nil {
		slog.Error("failed to write status line", "err", err)
		return err
	}

	return nil
}

func GetDefaultHeaders(contentLength int) *headers.Headers {
	h := headers.NewHeaders()

	h.Add("Content-Length", fmt.Sprintf("%d", contentLength))
	h.Add("Connection", "close")
	h.Add("Content-Type", "text/plain")

	return h
}

func WriteHeaders(w io.Writer, headers *headers.Headers) error {
	var mErr error = nil
	headers.ForEach(func(k, v string) {
		if mErr != nil {
			return
		}
		// write header
		if _, err := fmt.Fprintf(w, "%s: %s\r\n", k, v); err != nil {
			mErr = err
			slog.Error("failed to write header", "key", k, "val", v, "err", err)
		}
	})

	if mErr != nil {
		return mErr
	}

	// send the clrf
	if _, err := w.Write([]byte("\r\n")); err != nil {
		return err
	}

	return nil
}
