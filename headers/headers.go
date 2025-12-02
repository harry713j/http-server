package headers

import (
	"bytes"
	"fmt"
	"strings"
)

type Headers struct {
	headers map[string]string
}

func NewHeaders() *Headers {
	return &Headers{
		headers: make(map[string]string),
	}
}

// Return the values for the key if that key is present in Header, otherwise returns empty string ""
func (h *Headers) Get(key string) string {
	return h.headers[strings.ToLower(key)]
}

func (h *Headers) Add(key string, value string) {
	// check if the key is already exists or not
	key = strings.ToLower(key)

	if v, ok := h.headers[key]; !ok {
		h.headers[key] = value
	} else if v == value {
		return
	} else {
		h.headers[key] = fmt.Sprintf("%s, %s", v, value)
	}
}

func (h *Headers) Remove(key string) {
	key = strings.ToLower(key)
	delete(h.headers, key)
}

func (h *Headers) Replace(key string, value string) {
	key = strings.ToLower(key)
	h.headers[key] = value
}

func (h *Headers) Size() int {
	return len(h.headers)
}

// ForEach runs the callback for each key and value
func (h *Headers) ForEach(callback func(k, v string)) {
	for key, val := range h.headers {
		callback(key, val)
	}
}

func (h *Headers) Parse(b []byte) (int, bool, error) {
	crlf := []byte("\r\n")

	read := 0 //
	done := false

	for {
		idx := bytes.Index(b[read:], crlf)

		if idx == -1 {
			return 0, false, nil
		}

		if idx == 0 {
			done = true
			read += len(crlf)
			break
		}

		key, value, err := parseHeader(b[read : read+idx])
		if err != nil {
			return 0, false, err
		}

		read += idx + len(crlf)
		h.Add(string(key), string(value))
	}

	return read, done, nil
}

func parseHeader(fieldLine []byte) (string, string, error) {
	parts := bytes.SplitN(fieldLine, []byte(":"), 2)
	if len(parts) != 2 {
		return "", "", fmt.Errorf("malformed field line")
	}

	key := parts[0]
	value := bytes.TrimSpace(parts[1])

	if bytes.HasSuffix(key, []byte(" ")) {
		return "", "", fmt.Errorf("malformed field name")
	}

	// check if the key is valid
	key = bytes.TrimSpace(key)
	if !validKey(key) {
		return "", "", fmt.Errorf("malformed field name")
	}

	return string(key), string(value), nil
}

func validKey(key []byte) bool {
	allowedChar := []byte("!#$%&'*+-.^_`|~")
	for _, ch := range key {
		valid := false
		if ch >= 'A' && ch <= 'Z' ||
			ch >= 'a' && ch <= 'z' ||
			ch >= '0' && ch <= '9' {
			valid = true
		} else if bytes.ContainsRune(allowedChar, rune(ch)) {
			valid = true
		}

		if !valid {
			return false
		}
	}

	return true
}
