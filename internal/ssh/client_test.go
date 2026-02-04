package ssh

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadHostKeyCallbackCreatesKnownHosts(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("HOME", tmp)

	cb, err := loadHostKeyCallback()
	if err != nil {
		t.Fatalf("loadHostKeyCallback error: %v", err)
	}
	if cb == nil {
		t.Fatalf("expected callback, got nil")
	}

	knownHostsPath := filepath.Join(tmp, ".ssh", "known_hosts")
	if _, err := os.Stat(knownHostsPath); err != nil {
		t.Fatalf("expected known_hosts to be created: %v", err)
	}
}
