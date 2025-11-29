package request

import (
	"fmt"
	"io"
	"testing"
)

type chunkReader struct {
	data              string
	numOfBytesPerRead int
	pos               int
}

// chunk reader implements the reader interface
// Read reads up to len(p) or numOfBytesPerRead bytes from the string per call
// its useful for simulating reading a variable number of bytes per chunk from a network connection
func (cr *chunkReader) Read(b []byte) (int, error) {
	// if all the data is copied to b
	if cr.pos >= len(cr.data) {
		return 0, io.EOF
	}
	// this line for last chunks, because there will be the case where numOfBytesPerRead > number of bytes left in data
	endIdx := min(cr.pos+cr.numOfBytesPerRead, len(cr.data))
	// copying from last copied position to endIndex
	n := copy(b, cr.data[cr.pos:endIdx])
	// increasing pos by number of bytes read
	cr.pos += n
	return n, nil
}

func TestRequestParser(t *testing.T) {
	tests := []struct {
		name        string
		reader      *chunkReader
		wantMethod  string
		wantTarget  string
		wantVersion string
		wantErr     bool
	}{
		{
			name: "Test: Good GET Request line",
			reader: &chunkReader{
				data:              "GET / HTTP/1.1\r\nHost: localhost:8080\r\nUser-Agent: curl/7.81.0\r\nAccept: */*\r\n\r\n",
				numOfBytesPerRead: 3,
			},
			wantMethod:  "GET",
			wantTarget:  "/",
			wantVersion: "1.1",
			wantErr:     false,
		},
		{
			name: "Test: Good GET Request line with path",
			reader: &chunkReader{
				data:              "GET /coffee HTTP/1.1\r\nHost: localhost:8080\r\nUser-Agent: curl/7.81.0\r\nAccept: */*\r\n\r\n",
				numOfBytesPerRead: 3,
			},
			wantMethod:  "GET",
			wantTarget:  "/coffee",
			wantVersion: "1.1",
			wantErr:     false,
		},
		{
			name: "Test: Invalid number of parts in request line",
			reader: &chunkReader{
				data:              "/coffee HTTP/1.1\r\nHost: localhost:8080\r\nUser-Agent: curl/7.81.0\r\nAccept: */*\r\n\r\n",
				numOfBytesPerRead: 1,
			},
			wantMethod:  "",
			wantTarget:  "/coffee",
			wantVersion: "1.1",
			wantErr:     true,
		},
		{
			name: "Test: Good POST with path",
			reader: &chunkReader{
				data:              "POST /coffee HTTP/1.1\r\nHost: localhost:8080\r\nUser-Agent: curl/7.81.0\r\nAccept: */*\r\nContent-Length: 22\r\n\r\n{\"flavour\":\"darkmode\"}",
				numOfBytesPerRead: 3,
			},
			wantMethod:  "POST",
			wantTarget:  "/coffee",
			wantVersion: "1.1",
			wantErr:     false,
		},
		{
			name: "Test: Invalid version in request line ",
			reader: &chunkReader{
				data:              "GET /coffee HTTP/3.2\r\nHost: localhost:8080\r\nUser-Agent: curl/7.81.0\r\nAccept: */*\r\n\r\n",
				numOfBytesPerRead: 2,
			},
			wantMethod:  "GET",
			wantTarget:  "/coffee",
			wantVersion: "1.1",
			wantErr:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r, err := RequestParser(tt.reader)
			if tt.wantErr && err == nil {
				t.Fatalf("expected an error, but got none")
				return
			}

			if !tt.wantErr && err != nil {
				t.Fatalf("expected no error, but got one")
				return
			}

			if !tt.wantErr && r == nil {
				t.Fatalf("expected a request, but got none")
				return
			}

			if r == nil {
				return
			}

			if r.RequestLine.Method != tt.wantMethod {
				t.Fatalf("got method = %v, want %v", r.RequestLine.Method, tt.wantMethod)
			}
			if r.RequestLine.RequestTarget != tt.wantTarget {
				t.Fatalf("got target = %v, want %v", r.RequestLine.RequestTarget, tt.wantTarget)
			}
			if r.RequestLine.HttpVersion != tt.wantVersion {
				t.Fatalf("got version = %v, want %v", r.RequestLine.HttpVersion, tt.wantVersion)
			}
		})
	}
}

func TestRequestParserForHeader(t *testing.T) {
	tests := []struct {
		name        string
		reader      *chunkReader
		wantHeaders map[string]string
		wantErr     bool
	}{
		{
			name: "Test: Standard Headers",
			reader: &chunkReader{
				data:              "GET / HTTP/1.1\r\nHost: localhost:8080\r\nUser-Agent: curl/7.81.0\r\nAccept: */*\r\n\r\n",
				numOfBytesPerRead: 3,
			},
			wantHeaders: map[string]string{
				"host":       "localhost:8080",
				"user-agent": "curl/7.81.0",
				"accept":     "*/*",
			},
			wantErr: false,
		},
		{
			name: "Test: Malformed Header",
			reader: &chunkReader{
				data:              "GET / HTTP/1.1\r\nHost localhost:8080\r\n\r\n",
				numOfBytesPerRead: 3,
			},
			wantHeaders: map[string]string{},
			wantErr:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r, err := RequestParser(tt.reader)
			if tt.wantErr && err == nil {
				t.Fatalf("expected an error, but got none")
				return
			}

			if !tt.wantErr && err != nil {
				t.Fatalf("expected no error, but got one")
				return
			}

			if tt.wantErr && r != nil {
				t.Fatalf("expected request nil, got %v", r)
				return
			}

			if !tt.wantErr && r == nil {
				t.Fatal("expected request not nil, got nil")
				return
			}

			if r == nil {
				return
			}

			// compare two map if they not equal then test failed
			if len(tt.wantHeaders) != r.Headers.Size() {
				t.Errorf("expected size of header=%d, got=%d", len(tt.wantHeaders), r.Headers.Size())
			}

			// compare each key is exists in the map or not
			for wK, wV := range tt.wantHeaders {
				v := r.Headers.Get(wK)

				if v == "" || v != wV {
					t.Errorf("headers key-value not matching, expected value %s for key %s, got %s", wV, wK, v)
					return
				}
			}
		})
	}
}

func TestParseBody(t *testing.T) {
	tests := []struct {
		name     string
		reader   *chunkReader
		wantBody string
		wantErr  bool
	}{
		{
			name: "Test: Standard Body",
			reader: &chunkReader{
				data: "POST /submit HTTP/1.1\r\n" +
					"Host: localhost:42069\r\n" +
					"Content-Length: 13\r\n" +
					"\r\n" +
					"hello world!\n",
				numOfBytesPerRead: 3,
			},
			wantBody: "hello world!\n",
			wantErr:  false,
		},
		{
			name: "Test: Body shorter than reported content length",
			reader: &chunkReader{
				data: "POST /submit HTTP/1.1\r\n" +
					"Host: localhost:42069\r\n" +
					"Content-Length: 20\r\n" +
					"\r\n" +
					"partial content",
				numOfBytesPerRead: 3,
			},
			wantBody: "",
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r, err := RequestParser(tt.reader)

			fmt.Printf("r: %v, err: %v\n", r, err)
			if tt.wantErr && err == nil {
				t.Fatalf("expected an error, but got none")
				return
			}

			if !tt.wantErr && err != nil {
				t.Fatalf("expected no error, but got one")
				return
			}

			if tt.wantErr && r != nil {
				t.Fatalf("expected request nil, got %v", r)
				return
			}

			if !tt.wantErr && r == nil {
				t.Fatal("expected request not nil, got nil")
				return
			}

			if r == nil {
				return
			}

			fmt.Printf("body: %s\n", r.Body)

			if tt.wantBody != string(r.Body) {
				t.Errorf("expected body=%s, got %s", tt.wantBody, string(r.Body))
			}

		})
	}
}
