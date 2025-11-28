package headers

import (
	"testing"
)

func TestParse(t *testing.T) {
	tests := []struct {
		name     string
		data     string
		wantN    int
		wantDone bool
		wantErr  bool
	}{
		{
			name:     "Test: Valid single header",
			data:     "Host: localhost:8080\r\n\r\n",
			wantN:    24,
			wantDone: true,
			wantErr:  false,
		},
		{
			name:     "Test: Invalid spacing header",
			data:     "       Host : localhost:8080       \r\n\r\n",
			wantN:    0,
			wantDone: false,
			wantErr:  true,
		},
		{
			name:     "Test: Valid single header with extra space",
			data:     "       Host: localhost:8080       \r\n\r\n",
			wantN:    38,
			wantDone: true,
			wantErr:  false,
		},
		{
			name:     "Test: Valid 2 header",
			data:     "Host: localhost:8080\r\nAccept: application/json\r\n\r\n",
			wantN:    50,
			wantDone: true,
			wantErr:  false,
		},
		{
			name:     "Test: Invalid character in header",
			data:     "H©st: localhost:42069\r\n\r\n",
			wantN:    0,
			wantDone: false,
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// write test
			headers := NewHeaders()
			n, done, err := headers.Parse([]byte(tt.data))

			if tt.wantErr && err == nil {
				t.Errorf("Expected error, but got none")
				return
			}

			if !tt.wantErr && err != nil {
				t.Error("Expected no error, but got one")
				return
			}

			if tt.wantErr && len(headers.headers) > 0 {
				t.Error("Expected nil header, got non-nil header")
				return
			}

			if !tt.wantErr && len(headers.headers) == 0 {
				t.Error("Expected a non-nil header, got a nil header")
				return
			}

			if tt.wantN != n {
				t.Errorf("Expected n=%d, got n=%d", tt.wantN, n)
			}

			if tt.wantDone != done {
				t.Errorf("Expected done=%v, got done=%v", tt.wantDone, done)
			}
		})
	}

}
