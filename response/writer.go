package response

import (
	"fmt"
	"io"

	"github.com/harry713j/http-server-go/headers"
)

type writerState int

type Writer struct {
	w     io.Writer
	state writerState
}

const (
	StateWriteStatus writerState = iota
	StateWriteHeader
	StateWriteBody
	StateWriteDone
)

func NewWriter(w io.Writer) *Writer {
	return &Writer{w: w, state: StateWriteStatus}
}

func (wr *Writer) WriteStatusLine(code StatusCode) error {
	if wr.state != StateWriteStatus {
		return fmt.Errorf("status line should be written first")
	}

	if err := WriteStatusLine(wr.w, code); err != nil {
		return err
	}

	wr.state = StateWriteHeader
	return nil
}

func (wr *Writer) WriteHeaders(headers *headers.Headers) error {
	if wr.state != StateWriteHeader {
		return fmt.Errorf("header should be written after status line")
	}

	if err := WriteHeaders(wr.w, headers); err != nil {
		return err
	}

	wr.state = StateWriteBody
	return nil
}

func (wr *Writer) WriteBody(b []byte) (int, error) {
	if wr.state != StateWriteBody {
		return 0, fmt.Errorf("body should be written after headers")
	}

	n, err := wr.w.Write(b)
	if err != nil {
		return 0, err
	}

	wr.state = StateWriteDone
	return n, nil
}
