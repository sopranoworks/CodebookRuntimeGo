package codebook_runtime

import (
	"bytes"
	"testing"
)

func TestVLongEncoding(t *testing.T) {
	tests := []struct {
		name     string
		value    VLong
		expected []byte
	}{
		{"zero", VLong(0), []byte{0x80}},
		{"one", VLong(1), []byte{0x81}},
		{"127", VLong(127), []byte{0x3F, 0x81}},
		{"128", VLong(128), []byte{0x00, 0x82}},
		{"255", VLong(255), []byte{0x3F, 0x83}},
		{"256", VLong(256), []byte{0x00, 0x84}},
		{"16383", VLong(16383), []byte{0x3F, 0x7F, 0x81}},
		{"16384", VLong(16384), []byte{0x00, 0x00, 0x82}},
		{"-1", VLong(-1), []byte{0xc0}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.value.ToBytes()
			if !bytes.Equal(result, tt.expected) {
				t.Errorf("VLong(%d).ToBytes() = %v, want %v", tt.value, result, tt.expected)
			}
		})
	}
}

func TestVLongNegativeEncoding(t *testing.T) {
	tests := []struct {
		name  string
		value VLong
	}{
		{"negative one", VLong(-1)},
		{"negative 128", VLong(-128)},
		{"negative 1000", VLong(-1000)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.value.ToBytes()
			if len(result) == 0 {
				t.Errorf("VLong(%d).ToBytes() returned empty byte array", tt.value)
			}
		})
	}
}

func TestDecodeVLong(t *testing.T) {
	tests := []struct {
		name     string
		input    []byte
		expected VLong
		hasError bool
	}{
		{"zero", []byte{0x80}, VLong(0), false},
		{"one", []byte{0x81}, VLong(1), false},
		{"127", []byte{0x3F, 0x81}, VLong(127), false},
		{"128", []byte{0x00, 0x82}, VLong(128), false},
		{"255", []byte{0x3F, 0x83}, VLong(255), false},
		{"256", []byte{0x00, 0x84}, VLong(256), false},
		{"16383", []byte{0x3F, 0x7F, 0x81}, VLong(16383), false},
		{"16384", []byte{0x00, 0x00, 0x82}, VLong(16384), false},
		{"empty", []byte{}, VLong(0), true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reader := &BytesReader{*bytes.NewReader(tt.input)}
			result, err := reader.DecodeVLong()
			if tt.hasError {
				if err == nil {
					t.Errorf("DecodeVLong() expected error but got none")
				}
				return
			}
			if err != nil {
				t.Errorf("DecodeVLong() unexpected error: %v", err)
				return
			}
			if result != tt.expected {
				t.Errorf("DecodeVLong() = %d, want %d", result, tt.expected)
			}
		})
	}
}

func TestVLongEdgeCases(t *testing.T) {
	tests := []struct {
		name  string
		value VLong
	}{
		{"max int64", VLong(9223372036854775807)},
		{"min int64", VLong(-9223372036854775808)},
		{"large positive", VLong(1000000000)},
		{"large negative", VLong(-1000000000)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			encoded := tt.value.ToBytes()
			if len(encoded) == 0 {
				t.Errorf("VLong(%d).ToBytes() returned empty array", tt.value)
			}
		})
	}
}

func TestVLongRoundTrip(t *testing.T) {
	tests := []VLong{
		0, 1, 127, 128, 255, 256, 1000, 16383, 16384, 100000, 1000000,
		-1, -127, -128, -255, -256, -1000, -16383, -16384, -100000, -1000000,
	}

	for _, original := range tests {
		t.Run("", func(t *testing.T) {
			encoded := original.ToBytes()
			reader := &BytesReader{*bytes.NewReader(encoded)}
			decoded, err := reader.DecodeVLong()
			if err != nil {
				t.Errorf("DecodeVLong() error: %v", err)
				return
			}
			if decoded != original {
				t.Errorf("Round trip failed: original=%d, decoded=%d", original, decoded)
			}
		})
	}
}

func TestVLongToBytes(t *testing.T) {
	v := VLong(12345)
	result := v.ToBytes()
	if len(result) == 0 {
		t.Error("ToBytes() returned empty byte array")
	}

	reader := &BytesReader{*bytes.NewReader(result)}
	decoded, err := reader.DecodeVLong()
	if err != nil {
		t.Errorf("DecodeVLong() error: %v", err)
	}
	if decoded != v {
		t.Errorf("ToBytes/Decode mismatch: expected %d, got %d", v, decoded)
	}
}
