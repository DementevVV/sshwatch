package ssh

import (
	"fmt"
	"os"
	"path/filepath"

	"golang.org/x/crypto/ssh/knownhosts"
)

func IsHostKeyError(err error) (*HostKeyInfo, bool) {
	if err == nil {
		return nil, false
	}
	if hkErr, ok := err.(*HostKeyError); ok {
		return &hkErr.Info, true
	}
	return nil, false
}

func TrustHostKey(info HostKeyInfo) error {
	if info.KnownHostsPath == "" {
		return fmt.Errorf("known_hosts path is not set")
	}
	if info.Key == nil {
		return fmt.Errorf("host key is missing")
	}
	if err := os.MkdirAll(filepath.Dir(info.KnownHostsPath), 0700); err != nil {
		return fmt.Errorf("failed to create .ssh dir: %w", err)
	}
	file, err := os.OpenFile(info.KnownHostsPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return fmt.Errorf("failed to open known_hosts: %w", err)
	}
	defer func() { _ = file.Close() }()

	addresses := make([]string, 0, 2)
	if info.Hostname != "" {
		addresses = append(addresses, info.Hostname)
	}
	if info.RemoteAddr != "" {
		addresses = append(addresses, info.RemoteAddr)
	}
	if len(addresses) == 0 {
		return fmt.Errorf("missing host address")
	}

	line := knownhosts.Line(addresses, info.Key)
	if _, err := file.WriteString(line + "\n"); err != nil {
		return fmt.Errorf("failed to write known_hosts: %w", err)
	}
	return nil
}
