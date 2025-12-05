package response

import (
	"fmt"
	"io"

	"github.com/harry713j/http-server-go/headers"
)

type writerState int

type Writer struct {
	writer io.Writer
	state  writerState
}

const (
	StateWriteStatus writerState = iota
	StateWriteHeader
	StateWriteBody
	StateWriteDone
)

func NewWriter(w io.Writer) *Writer {
	return &Writer{writer: w, state: StateWriteStatus}
}

func (w *Writer) WriteStatusLine(code StatusCode) error {
	if w.state != StateWriteStatus {
		return fmt.Errorf("status line should be written first")
	}

	if err := WriteStatusLine(w.writer, code); err != nil {
		return err
	}

	w.state = StateWriteHeader
	return nil
}

func (w *Writer) WriteHeaders(headers *headers.Headers) error {
	if w.state != StateWriteHeader {
		return fmt.Errorf("header should be written after status line")
	}

	if err := WriteHeaders(w.writer, headers); err != nil {
		return err
	}

	w.state = StateWriteBody
	return nil
}

func (w *Writer) WriteBody(b []byte) (int, error) {
	if w.state != StateWriteBody {
		return 0, fmt.Errorf("body should be written after headers")
	}

	n, err := w.writer.Write(b)
	if err != nil {
		return 0, err
	}

	w.state = StateWriteDone
	return n, nil
}

func (w *Writer) WriteChunkedBody(b []byte) (int, error) {
	if w.state != StateWriteBody {
		return 0, fmt.Errorf("body should be written after headers")
	}

	chunkedHeader := fmt.Sprintf("%x\r\n", len(b))
	if _, err := w.writer.Write([]byte(chunkedHeader)); err != nil {
		return 0, err
	}
	// merge the b with \r\n
	b = append(b, []byte("\r\n")...)
	n, err := w.writer.Write(b)
	if err != nil {
		return 0, err
	}

	return n, nil
}

func (w *Writer) WriteChunkedBodyDone() (int, error) {
	if w.state != StateWriteBody {
		return 0, fmt.Errorf("body should be written after headers")
	}

	n, err := w.writer.Write([]byte("0\r\n"))
	if err != nil {
		return 0, err
	}

	w.state = StateWriteDone
	return n, nil
}

func (w *Writer) WriteTrailers(trailers *headers.Headers) error {
	if err := WriteHeaders(w.writer, trailers); err != nil {
		return err
	}

	return nil
}
