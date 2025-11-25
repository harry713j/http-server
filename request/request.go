package request

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"unicode"
)

type parserState string

type RequestLine struct {
	HttpVersion   string
	RequestTarget string
	Method        string
}

type Request struct {
	RequestLine RequestLine
	Headers     map[string]string
	Body        []byte
	state       parserState
}

var (
	stateInit parserState = "init"
	stateDone parserState = "done"
)

const crlf = "\r\n"

var (
	ErrMalformedRequestLine = fmt.Errorf("malformed request-line")
	ErrUnsupportedHttp      = fmt.Errorf("http version is not supported")
)

func newRequest() *Request {
	return &Request{
		state: stateInit,
	}
}

func RequestParser(r io.Reader) (*Request, error) {
	request := newRequest()
	// buffer to store the data stream
	buf := make([]byte, 1024)
	bufLen := 0 // keep track of how much we read

	for !request.done() {
		readN, err := r.Read(buf[bufLen:])
		if err != nil {
			if errors.Is(err, io.EOF) {

				// check if the state is done or not

				break
			}

			slog.Error("failed to read request", "err", err)
			return nil, err
		}

		bufLen += readN

		parsedN, err := request.parse(buf[:bufLen])
		if err != nil {
			slog.Error("failed to parse request", "err", err)
			return nil, err
		}

		// shifting the unparsed data to front
		copy(buf, buf[parsedN:bufLen])
		bufLen -= parsedN
	}

	return request, nil
}

func parseRequestLine(b []byte) (*RequestLine, int, error) {
	// find the index of '\r\n'
	idx := bytes.Index(b, []byte(crlf))
	if idx == -1 {
		// that means the message is not parsed till the first crlf or the parsing of the request line or in general the start line is not completed yet
		return nil, 0, nil
	}

	requestLine := b[:idx]
	read := len(requestLine)

	// separate part of the request line
	parts := bytes.Split(requestLine, []byte(" "))
	// check if all three parts are present
	if len(parts) != 3 {
		return nil, 0, ErrMalformedRequestLine
	}

	rl := &RequestLine{
		Method:        string(parts[0]),
		RequestTarget: string(parts[1]),
		HttpVersion:   string(parts[2][5:]),
	}

	if !rl.validMethod() {
		return nil, 0, ErrMalformedRequestLine
	}

	if !rl.validHttp() {
		return nil, 0, ErrUnsupportedHttp
	}

	return rl, read, nil
}

func (r *Request) parse(data []byte) (int, error) {
	read := 0

	switch r.state {
	case stateInit:
		// parse the request-line
		rl, n, err := parseRequestLine(data[read:])
		if err != nil {
			return 0, err
		}

		// didn't parse any data
		if n == 0 {
			break
		}

		read += n
		r.RequestLine = *rl
		r.state = stateDone

		return read, nil
	case stateDone:
		break
	}

	return read, nil
}

func (rl *RequestLine) validHttp() bool {
	return rl.HttpVersion == "1.1"
}

// uppercase method
func (rl *RequestLine) validMethod() bool {
	// how can i check all the rune in a string are in uppercase
	for _, r := range rl.Method {
		if !unicode.IsUpper(r) {
			return false
		}
	}

	return true
}

func (r *Request) done() bool {
	return r.state == stateDone
}
