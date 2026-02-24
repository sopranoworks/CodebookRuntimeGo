package codebook_runtime

import (
	"bytes"
	"testing"
)

func TestNewStringN(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		limit    int
		expected string
		expLen   int
	}{
		{
			name:     "string shorter than limit",
			input:    "hello",
			limit:    10,
			expected: "hello",
			expLen:   5,
		},
		{
			name:     "string equal to limit",
			input:    "hello",
			limit:    5,
			expected: "hello",
			expLen:   5,
		},
		{
			name:     "string longer than limit",
			input:    "hello world",
			limit:    5,
			expected: "hello",
			expLen:   5,
		},
		{
			name:     "empty string",
			input:    "",
			limit:    5,
			expected: "",
			expLen:   0,
		},
		{
			name:     "unicode string within limit",
			input:    "hello世界",
			limit:    10,
			expected: "hello世界",
			expLen:   7,
		},
		{
			name:     "unicode string exceeds limit",
			input:    "hello世界",
			limit:    5,
			expected: "hello",
			expLen:   5,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := NewStringN(tt.input, tt.limit)
			if result.String() != tt.expected {
				t.Errorf("NewStringN(%q, %d).String() = %q, want %q", tt.input, tt.limit, result.String(), tt.expected)
			}
			if len(result.Value) != tt.expLen {
				t.Errorf("NewStringN(%q, %d) length = %d, want %d", tt.input, tt.limit, len(result.Value), tt.expLen)
			}
			if result.Limit != tt.limit {
				t.Errorf("NewStringN(%q, %d).Limit = %d, want %d", tt.input, tt.limit, result.Limit, tt.limit)
			}
		})
	}
}

func TestStringN_String(t *testing.T) {
	tests := []struct {
		name     string
		value    []rune
		expected string
	}{
		{
			name:     "ascii string",
			value:    []rune("hello"),
			expected: "hello",
		},
		{
			name:     "unicode string",
			value:    []rune("hello世界"),
			expected: "hello世界",
		},
		{
			name:     "empty string",
			value:    []rune(""),
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &StringN{Value: tt.value, Limit: len(tt.value)}
			result := s.String()
			if result != tt.expected {
				t.Errorf("StringN.String() = %q, want %q", result, tt.expected)
			}
		})
	}
}

func TestDecodeStringN(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		limit     int
		expected  string
		expectErr bool
	}{
		{
			name:      "valid string within limit",
			input:     "hello",
			limit:     10,
			expected:  "hello",
			expectErr: false,
		},
		{
			name:      "valid string equal to limit",
			input:     "hello",
			limit:     5,
			expected:  "hello",
			expectErr: false,
		},
		{
			name:      "valid string exceeds limit",
			input:     "hello world",
			limit:     5,
			expected:  "hello",
			expectErr: false,
		},
		{
			name:      "empty string",
			input:     "",
			limit:     5,
			expected:  "",
			expectErr: false,
		},
		{
			name:      "unicode string",
			input:     "世界",
			limit:     10,
			expected:  "世界",
			expectErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create a VLong for the length and encode it
			buf := NewStringN(tt.input, tt.limit).ToBytes()

			reader := &BytesReader{Reader: *bytes.NewReader(buf)}
			result, err := reader.DecodeStringN(tt.limit)

			if tt.expectErr {
				if err == nil {
					t.Errorf("DecodeStringN() expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Errorf("DecodeStringN() unexpected error: %v", err)
				return
			}

			if result.String() != tt.expected {
				t.Errorf("DecodeStringN() = %q, want %q", result.String(), tt.expected)
			}

			if result.Limit != tt.limit {
				t.Errorf("DecodeStringN().Limit = %d, want %d", result.Limit, tt.limit)
			}
		})
	}
}

func TestDecodeStringN_Errors(t *testing.T) {
	tests := []struct {
		name  string
		input []byte
		limit int
	}{
		{
			name:  "empty buffer",
			input: []byte{},
			limit: 5,
		},
		{
			name:  "incomplete vlong",
			input: []byte{0xFF},
			limit: 5,
		},
		{
			name:  "vlong but no string data",
			input: VLong(10).ToBytes(),
			limit: 5,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reader := &BytesReader{Reader: *bytes.NewReader(tt.input)}
			_, err := reader.DecodeStringN(tt.limit)
			if err == nil {
				t.Errorf("DecodeStringN() expected error, got nil")
			}
		})
	}
}
