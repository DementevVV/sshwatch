package ssh

import (
	"bytes"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"time"

	xssh "golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"
)

type Client struct {
	addr     string
	user     string
	password string
	conn     *xssh.Client
}

type HostKeyInfo struct {
	Hostname       string
	RemoteAddr     string
	Fingerprint    string
	Key            xssh.PublicKey
	KnownHostsPath string
	IsMismatch     bool
}

type HostKeyError struct {
	Info HostKeyInfo
}

func (e *HostKeyError) Error() string {
	if e.Info.IsMismatch {
		return "known host key mismatch"
	}
	return "known host key is unknown"
}

func NewClient(user, password, host string, port int) *Client {
	return &Client{
		addr:     net.JoinHostPort(host, fmt.Sprintf("%d", port)),
		user:     user,
		password: password,
	}
}

func (c *Client) Connect() error {
	hostKeyCallback, err := loadHostKeyCallback()
	if err != nil {
		return err
	}
	cfg := &xssh.ClientConfig{
		User:            c.user,
		Auth:            []xssh.AuthMethod{xssh.Password(c.password)},
		HostKeyCallback: hostKeyCallback,
		Timeout:         10 * time.Second,
	}
	conn, err := xssh.Dial("tcp", c.addr, cfg)
	if err != nil {
		return err
	}
	c.conn = conn
	return nil
}

func loadHostKeyCallback() (xssh.HostKeyCallback, error) {
	if os.Getenv("SSH_NOTIFICATION_INSECURE_HOSTKEY") == "1" {
		return xssh.InsecureIgnoreHostKey(), nil
	}
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("failed to resolve home dir: %w", err)
	}
	knownHostsPath := filepath.Join(homeDir, ".ssh", "known_hosts")
	if _, err := os.Stat(knownHostsPath); err != nil {
		if os.IsNotExist(err) {
			if err := os.MkdirAll(filepath.Dir(knownHostsPath), 0700); err != nil {
				return nil, fmt.Errorf("failed to create .ssh dir: %w", err)
			}
			file, err := os.OpenFile(knownHostsPath, os.O_CREATE|os.O_WRONLY, 0644)
			if err != nil {
				return nil, fmt.Errorf("failed to create known_hosts: %w", err)
			}
			_ = file.Close()
		}
		if !os.IsNotExist(err) {
			return nil, fmt.Errorf("failed to stat known_hosts: %w", err)
		}
	}
	baseCallback, err := knownhosts.New(knownHostsPath)
	if err != nil {
		return nil, err
	}
	return func(hostname string, remote net.Addr, key xssh.PublicKey) error {
		if err := baseCallback(hostname, remote, key); err != nil {
			if keyErr, ok := err.(*knownhosts.KeyError); ok {
				return &HostKeyError{
					Info: HostKeyInfo{
						Hostname:       hostname,
						RemoteAddr:     remote.String(),
						Fingerprint:    xssh.FingerprintSHA256(key),
						Key:            key,
						KnownHostsPath: knownHostsPath,
						IsMismatch:     len(keyErr.Want) > 0,
					},
				}
			}
			return err
		}
		return nil
	}, nil
}

func (c *Client) Close() error {
	if c.conn == nil {
		return nil
	}
	return c.conn.Close()
}

// Run executes a command on the remote server
func (c *Client) Run(command string) (string, error) {
	session, err := c.conn.NewSession()
	if err != nil {
		return "", fmt.Errorf("failed to create session: %w", err)
	}
	defer func() { _ = session.Close() }()

	out, err := session.CombinedOutput(command)
	output := string(out)
	if err != nil {
		// Include command output in error for better debugging
		if output != "" {
			return output, fmt.Errorf("command failed: %w\nOutput: %s", err, output)
		}
		return output, fmt.Errorf("command failed: %w", err)
	}
	return output, nil
}

// RunSudo executes a command with sudo, passing the password via stdin
func (c *Client) RunSudo(command string) (string, error) {
	session, err := c.conn.NewSession()
	if err != nil {
		return "", fmt.Errorf("failed to create session: %w", err)
	}
	defer func() { _ = session.Close() }()

	// Request a PTY for sudo
	modes := xssh.TerminalModes{
		xssh.ECHO:          0,     // disable echoing
		xssh.TTY_OP_ISPEED: 14400, // input speed
		xssh.TTY_OP_OSPEED: 14400, // output speed
	}
	if err := session.RequestPty("xterm", 80, 40, modes); err != nil {
		return "", fmt.Errorf("failed to request PTY: %w", err)
	}

	// Set up stdin to pass password
	stdin, err := session.StdinPipe()
	if err != nil {
		return "", fmt.Errorf("failed to create stdin pipe: %w", err)
	}

	// Capture output
	var stdout, stderr bytes.Buffer
	session.Stdout = &stdout
	session.Stderr = &stderr

	// Use sudo -S to read password from stdin
	sudoCmd := fmt.Sprintf("sudo -S %s", command)
	if err := session.Start(sudoCmd); err != nil {
		return "", fmt.Errorf("failed to start command: %w", err)
	}

	// Send password followed by newline
	_, err = fmt.Fprintf(stdin, "%s\n", c.password)
	if err != nil {
		return "", fmt.Errorf("failed to send password: %w", err)
	}
	_ = stdin.Close()

	// Wait for command to complete
	err = session.Wait()
	output := stdout.String() + stderr.String()

	// Clean up sudo password prompt from output
	output = cleanSudoOutput(output)

	if err != nil {
		if output != "" {
			return output, fmt.Errorf("command failed: %w\nOutput: %s", err, output)
		}
		return output, fmt.Errorf("command failed: %w", err)
	}
	return output, nil
}

// cleanSudoOutput removes sudo password prompts and other noise from output
func cleanSudoOutput(output string) string {
	lines := strings.Split(output, "\n")
	var cleanLines []string
	for _, line := range lines {
		// Skip sudo password prompt lines
		if strings.Contains(line, "[sudo] password") ||
			strings.Contains(line, "Password:") ||
			strings.HasPrefix(strings.TrimSpace(line), "[sudo]") {
			continue
		}
		cleanLines = append(cleanLines, line)
	}
	return strings.TrimSpace(strings.Join(cleanLines, "\n"))
}

func (c *Client) runWithStdin(command string, data []byte) error {
	session, err := c.conn.NewSession()
	if err != nil {
		return err
	}
	defer func() { _ = session.Close() }()

	stdin, err := session.StdinPipe()
	if err != nil {
		return err
	}

	if err := session.Start(command); err != nil {
		return err
	}
	if _, err := stdin.Write(data); err != nil {
		_ = stdin.Close()
		return err
	}
	_ = stdin.Close()
	return session.Wait()
}

func (c *Client) UploadBytes(data []byte, remotePath string, mode string) error {
	// Use a different approach: write to temp file then sudo mv
	tmpFile := fmt.Sprintf("/tmp/ssh-upload-%d", time.Now().UnixNano())

	// First write to temp location (no sudo needed)
	if err := c.runWithStdin(fmt.Sprintf("cat > %s", shellQuote(tmpFile)), data); err != nil {
		return fmt.Errorf("failed to write temp file: %w", err)
	}

	// Move to final location with sudo
	if _, err := c.RunSudo(fmt.Sprintf("mv %s %s", shellQuote(tmpFile), shellQuote(remotePath))); err != nil {
		// Clean up temp file on error
		_, _ = c.Run(fmt.Sprintf("rm -f %s", shellQuote(tmpFile)))
		return fmt.Errorf("failed to move file to destination: %w", err)
	}

	// Set permissions with sudo
	if mode != "" {
		if _, err := c.RunSudo(fmt.Sprintf("chmod %s %s", shellQuote(mode), shellQuote(remotePath))); err != nil {
			return fmt.Errorf("failed to set permissions: %w", err)
		}
	}
	return nil
}
