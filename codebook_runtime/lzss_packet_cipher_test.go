package codebook_runtime

import (
	"bytes"
	"math/rand"
	"testing"
)

func TestLzssPacketCipher_EncryptDecrypt(t *testing.T) {
	cipher := &LzssPacketCipher{}

	t.Run("normally success", func(t *testing.T) {
		input := []byte{0, 0, 0, 0, 0, 0, 0, 0}
		enc, err := cipher.Encrypt(input)
		if err != nil {
			t.Fatalf("expected encryption to succeed, got %v", err)
		}
		if len(enc) != 5 {
			t.Errorf("expected encrypted length to be 5, got %d", len(enc))
		}

		dec, err := cipher.Decrypt(enc)
		if err != nil {
			t.Fatalf("expected decryption to succeed, got %v", err)
		}
		if !bytes.Equal(input, dec) {
			t.Errorf("expected %v, got %v", input, dec)
		}
	})

	t.Run("normally success 2", func(t *testing.T) {
		src := "0123456789ABCDEF0123456789ABCDEF0123456789ABCDEF0123456789ABCDEF"
		input := []byte(src)
		enc, err := cipher.Encrypt(input)
		if err != nil {
			t.Fatalf("expected encryption to succeed, got %v", err)
		}
		if len(enc) != 27 {
			t.Errorf("expected encrypted length to be 27, got %d", len(enc))
		}

		dec, err := cipher.Decrypt(enc)
		if err != nil {
			t.Fatalf("expected decryption to succeed, got %v", err)
		}
		if !bytes.Equal(input, dec) {
			t.Errorf("expected %v, got %v", string(input), string(dec))
		}
	})

	t.Run("too short", func(t *testing.T) {
		input := []byte{0, 0, 0, 0, 0}
		enc, err := cipher.Encrypt(input)
		if err == nil {
			t.Fatalf("expected encryption to fail (too short), got %v", enc)
		}
	})

	t.Run("not match", func(t *testing.T) {
		src := "0123456789ABCDEF"
		input := []byte(src)
		enc, err := cipher.Encrypt(input)
		if err == nil {
			t.Fatalf("expected encryption to fail (not match), got %v", enc)
		}
	})

	t.Run("large random block", func(t *testing.T) {
		r := rand.New(rand.NewSource(42))
		input := make([]byte, 1024*64)
		for i := 0; i < len(input); i++ {
			input[i] = byte(r.Intn(256))
		}

		enc, err := cipher.Encrypt(input)
		if err == nil {
			dec, err := cipher.Decrypt(enc)
			if err != nil {
				t.Fatalf("expected decryption to succeed, got %v", err)
			}
			if !bytes.Equal(input, dec) {
				t.Errorf("expected decrypted to match input")
			}
		}
	})

	t.Run("large repetitive block", func(t *testing.T) {
		input := make([]byte, 1024*64)
		for i := 0; i < len(input); i++ {
			if i%2 == 0 {
				input[i] = 0xAA
			} else {
				input[i] = 0x55
			}
		}

		enc, err := cipher.Encrypt(input)
		if err != nil {
			t.Fatalf("expected encryption to succeed, got %v", err)
		}

		dec, err := cipher.Decrypt(enc)
		if err != nil {
			t.Fatalf("expected decryption to succeed, got %v", err)
		}
		if !bytes.Equal(input, dec) {
			t.Errorf("expected decrypted to match input")
		}
	})

	t.Run("large mixed block", func(t *testing.T) {
		r := rand.New(rand.NewSource(123))
		input := make([]byte, 1024*100)
		for i := 0; i < 100; i++ {
			pattern := make([]byte, 16)
			for p := 0; p < 16; p++ {
				pattern[p] = byte(r.Intn(256))
			}
			for j := 0; j < 1024; j++ {
				input[i*1024+j] = pattern[j%16]
			}
		}

		enc, err := cipher.Encrypt(input)
		if err == nil {
			dec, err := cipher.Decrypt(enc)
			if err != nil {
				t.Fatalf("expected decryption to succeed, got %v", err)
			}
			if !bytes.Equal(input, dec) {
				t.Errorf("expected decrypted to match input")
			}
		}
	})
}
