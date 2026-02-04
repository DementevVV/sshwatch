package crypto

import (
	"strings"
	"testing"
)

func TestGenerateKey(t *testing.T) {
	key1, err := GenerateKey()
	if err != nil {
		t.Fatalf("GenerateKey() failed: %v", err)
	}

	key2, err := GenerateKey()
	if err != nil {
		t.Fatalf("GenerateKey() failed: %v", err)
	}

	if key1 == key2 {
		t.Error("GenerateKey() produced identical keys, expected random keys")
	}

	if len(key1) == 0 {
		t.Error("GenerateKey() returned empty key")
	}
}

func TestNewEncryptor(t *testing.T) {
	tests := []struct {
		name    string
		keyB64  string
		wantErr bool
	}{
		{
			name:    "valid key",
			keyB64:  "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=",
			wantErr: false,
		},
		{
			name:    "invalid base64",
			keyB64:  "not-valid-base64!!!",
			wantErr: true,
		},
		{
			name:    "wrong key length",
			keyB64:  "c2hvcnQ=",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewEncryptor(tt.keyB64)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewEncryptor() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestEncryptDecrypt(t *testing.T) {
	key, err := GenerateKey()
	if err != nil {
		t.Fatalf("GenerateKey() failed: %v", err)
	}

	enc, err := NewEncryptor(key)
	if err != nil {
		t.Fatalf("NewEncryptor() failed: %v", err)
	}

	tests := []struct {
		name      string
		plaintext string
	}{
		{
			name:      "simple string",
			plaintext: "hello world",
		},
		{
			name:      "empty string",
			plaintext: "",
		},
		{
			name:      "unicode",
			plaintext: "Привет мир 🔐",
		},
		{
			name:      "special characters",
			plaintext: "password123!@#$%^&*()",
		},
		{
			name:      "multiline",
			plaintext: "line1\nline2\nline3",
		},
		{
			name:      "long text",
			plaintext: strings.Repeat("a", 1000),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ciphertext, err := enc.Encrypt(tt.plaintext)
			if err != nil {
				t.Fatalf("Encrypt() failed: %v", err)
			}

			if ciphertext == "" {
				t.Error("Encrypt() returned empty ciphertext")
			}
			if ciphertext == tt.plaintext {
				t.Error("Encrypt() returned plaintext unchanged")
			}

			decrypted, err := enc.Decrypt(ciphertext)
			if err != nil {
				t.Fatalf("Decrypt() failed: %v", err)
			}

			if decrypted != tt.plaintext {
				t.Errorf("Decrypt() = %q, want %q", decrypted, tt.plaintext)
			}
		})
	}
}

func TestEncryptDifferentNonces(t *testing.T) {
	key, err := GenerateKey()
	if err != nil {
		t.Fatalf("GenerateKey() failed: %v", err)
	}

	enc, err := NewEncryptor(key)
	if err != nil {
		t.Fatalf("NewEncryptor() failed: %v", err)
	}

	plaintext := "same message"

	cipher1, err := enc.Encrypt(plaintext)
	if err != nil {
		t.Fatalf("Encrypt() failed: %v", err)
	}

	cipher2, err := enc.Encrypt(plaintext)
	if err != nil {
		t.Fatalf("Encrypt() failed: %v", err)
	}

	if cipher1 == cipher2 {
		t.Error("Encrypt() produced identical ciphertext for same plaintext, expected different nonces")
	}

	dec1, _ := enc.Decrypt(cipher1)
	dec2, _ := enc.Decrypt(cipher2)

	if dec1 != plaintext || dec2 != plaintext {
		t.Error("Decryption failed for one or both ciphertexts")
	}
}

func TestDecryptInvalid(t *testing.T) {
	key, err := GenerateKey()
	if err != nil {
		t.Fatalf("GenerateKey() failed: %v", err)
	}

	enc, err := NewEncryptor(key)
	if err != nil {
		t.Fatalf("NewEncryptor() failed: %v", err)
	}

	tests := []struct {
		name       string
		ciphertext string
	}{
		{
			name:       "invalid base64",
			ciphertext: "not-valid-base64!!!",
		},
		{
			name:       "empty string",
			ciphertext: "",
		},
		{
			name:       "too short",
			ciphertext: "YWJj",
		},
		{
			name:       "corrupted data",
			ciphertext: "AAAAAAAAAAAAAAAAAAAAAAAAAAAA",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := enc.Decrypt(tt.ciphertext)
			if err == nil {
				t.Error("Decrypt() succeeded with invalid input, expected error")
			}
		})
	}
}

func TestDecryptWithWrongKey(t *testing.T) {
	key1, _ := GenerateKey()
	key2, _ := GenerateKey()

	enc1, _ := NewEncryptor(key1)
	enc2, _ := NewEncryptor(key2)

	plaintext := "secret message"

	ciphertext, err := enc1.Encrypt(plaintext)
	if err != nil {
		t.Fatalf("Encrypt() failed: %v", err)
	}

	_, err = enc2.Decrypt(ciphertext)
	if err == nil {
		t.Error("Decrypt() succeeded with wrong key, expected error")
	}
}
