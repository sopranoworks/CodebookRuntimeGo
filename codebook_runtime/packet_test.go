package codebook_runtime

import (
	"bytes"
	"errors"
	"testing"
)

// MockPacketCipher for testing Decode
type MockPacketCipher struct{}

func (m *MockPacketCipher) Encrypt(data []byte) ([]byte, error) {
	// Appends 0xFF to simulate encryption
	return append(data, 0xFF), nil
}

func (m *MockPacketCipher) Decrypt(data []byte) ([]byte, error) {
	if len(data) > 0 && data[len(data)-1] == 0xFF {
		return data[:len(data)-1], nil
	}
	return nil, errors.New("decryption failed")
}

func TestNewPacket(t *testing.T) {
	body := []byte{1, 2, 3}
	p := NewPacket(body)

	if p.encrypted {
		t.Error("NewPacket should not be encrypted")
	}
	if !bytes.Equal(p.body, body) {
		t.Errorf("Body mismatch: got %v, want %v", p.body, body)
	}
}

func TestNewEncryptedPacket(t *testing.T) {
	body := []byte{1, 2, 3}
	p := NewEncryptedPacket(body)

	if !p.encrypted {
		t.Error("NewEncryptedPacket should be encrypted")
	}
	if !bytes.Equal(p.body, body) {
		t.Errorf("Body mismatch: got %v, want %v", p.body, body)
	}
}

func TestPacket_Length(t *testing.T) {
	body := []byte{1, 2, 3, 4, 5}
	p := NewPacket(body)
	if p.Length() != 5 {
		t.Errorf("Length mismatch: got %d, want 5", p.Length())
	}
}

func TestPacket_ToBytes(t *testing.T) {
	// Case 1: Unencrypted
	body := []byte{1, 2, 3}
	p := NewPacket(body)
	// Length 3 -> VLong(3) -> 0x83
	// CRC32: 1+2+3=6. 6^0xFFFF = 0xFFF9.
	// int16ToBytesLE(0xFFF9) -> [0xF9, 0xFF] (Standard Little Endian)

	encoded := p.ToBytes()
	// VLong(3) -> 0x83
	// Body -> 1, 2, 3
	// CRC32 -> 0xF9, 0xFF
	expected := []byte{0x83, 1, 2, 3, 0xF9, 0xFF}
	if !bytes.Equal(encoded, expected) {
		t.Errorf("ToBytes unencrypted mismatch: got %v, want %v", encoded, expected)
	}

	// Case 2: Encrypted
	pEnc := NewEncryptedPacket(body)
	// Length -3 -> VLong(-3) -> 0xC2

	encodedEnc := pEnc.ToBytes()
	expectedEnc := []byte{0xC2, 1, 2, 3, 0xF9, 0xFF}
	if !bytes.Equal(encodedEnc, expectedEnc) {
		t.Errorf("ToBytes encrypted mismatch: got %v, want %v", encodedEnc, expectedEnc)
	}
}

func TestPacket_Decode(t *testing.T) {
	cipher := &MockPacketCipher{}

	// Case 1: Not encrypted
	body := []byte{1, 2, 3}
	p := NewPacket(body)
	decoded, err := p.Decode(cipher)
	if err != nil {
		t.Errorf("Decode failed for unencrypted packet: %v", err)
	}
	if decoded.encrypted {
		t.Error("Decoded packet should not be encrypted")
	}
	if !bytes.Equal(decoded.body, body) {
		t.Errorf("Decoded body mismatch: got %v, want %v", decoded.body, body)
	}

	// Case 2: Encrypted
	// We simulate a packet that has "encrypted" body.
	// Our mock decrypt expects 0xFF at the end.
	encryptedBody := []byte{1, 2, 3, 0xFF}
	pEnc := NewEncryptedPacket(encryptedBody)

	decodedEnc, err := pEnc.Decode(cipher)
	if err != nil {
		t.Errorf("Decode failed for encrypted packet: %v", err)
	}
	if decodedEnc.encrypted {
		t.Error("Decoded packet should not be encrypted")
	}
	expectedBody := []byte{1, 2, 3}
	if !bytes.Equal(decodedEnc.body, expectedBody) {
		t.Errorf("Decoded body mismatch: got %v, want %v", decodedEnc.body, expectedBody)
	}

	// Case 3: Decrypt error
	badBody := []byte{1, 2, 3} // Missing 0xFF
	pBad := NewEncryptedPacket(badBody)
	_, err = pBad.Decode(cipher)
	if err == nil {
		t.Error("Decode should fail for bad encrypted body")
	}
}
