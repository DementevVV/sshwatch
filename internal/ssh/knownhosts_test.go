package ssh

import (
	"crypto/rand"
	"crypto/rsa"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"
)

func TestTrustHostKeyWritesKnownHostsLine(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	signer, err := ssh.NewSignerFromKey(key)
	if err != nil {
		t.Fatalf("signer: %v", err)
	}

	tmpDir := t.TempDir()
	knownHostsPath := filepath.Join(tmpDir, "known_hosts")

	info := HostKeyInfo{
		Hostname:       "example.com:2222",
		RemoteAddr:     "203.0.113.10:2222",
		Key:            signer.PublicKey(),
		KnownHostsPath: knownHostsPath,
	}

	if err := TrustHostKey(info); err != nil {
		t.Fatalf("TrustHostKey: %v", err)
	}

	data, err := os.ReadFile(knownHostsPath)
	if err != nil {
		t.Fatalf("read known_hosts: %v", err)
	}

	line := strings.TrimSpace(string(data))
	if line == "" {
		t.Fatalf("expected known_hosts line, got empty")
	}

	expected := knownhosts.Line([]string{info.Hostname, info.RemoteAddr}, info.Key)
	if line != expected {
		t.Fatalf("unexpected line\nexpected: %s\nactual:   %s", expected, line)
	}
}

func TestIsHostKeyError(t *testing.T) {
	info := HostKeyInfo{Hostname: "example.com"}
	err := &HostKeyError{Info: info}

	got, ok := IsHostKeyError(err)
	if !ok {
		t.Fatalf("expected HostKeyError to be detected")
	}
	if got.Hostname != info.Hostname {
		t.Fatalf("unexpected host name: %s", got.Hostname)
	}
}
