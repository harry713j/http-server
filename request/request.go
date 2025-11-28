package request

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"unicode"

	"github.com/harry713j/http-server-go/headers"
)

type parserState string

type RequestLine struct {
	HttpVersion   string
	RequestTarget string
	Method        string
}

type Request struct {
	RequestLine RequestLine
	Headers     *headers.Headers
	Body        []byte
	state       parserState
}

var (
	stateInit   parserState = "init"
	stateHeader parserState = "header"
	stateDone   parserState = "done"
)

const crlf = "\r\n"

var (
	ErrMalformedRequestLine = fmt.Errorf("malformed request-line")
	ErrUnsupportedHttp      = fmt.Errorf("http version is not supported")
)

func newRequest() *Request {
	return &Request{
		state:   stateInit,
		Headers: headers.NewHeaders(),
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

	return rl, idx + 2, nil
}

func (r *Request) parse(data []byte) (int, error) {
	read := 0

	for {
		switch r.state {
		case stateInit:
			// parse the request-line
			rl, n, err := parseRequestLine(data[read:])
			if err != nil {
				return 0, err
			}

			// didn't parse any data because we have not get the \r\n
			if n == 0 {
				return 0, nil
			}

			read += n
			r.RequestLine = *rl
			r.state = stateHeader

		case stateHeader:
			n, done, err := r.Headers.Parse(data[read:])

			if err != nil {
				return 0, err
			}

			// if n == 0 i.e we don't have enough data to find \r\n in header-line
			// then we should return the number of bytes read for request line i.e. read
			if n == 0 {
				return read, nil
			}

			read += n

			if done {
				r.state = stateDone
			}

		case stateDone:
			return read, nil
		}
	}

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
