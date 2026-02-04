package ssh

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type AgentConfig struct {
	ServerName string
	BotToken   string
	ChatID     string
}

func RenderAgentConfig(cfg AgentConfig) []byte {
	return []byte(fmt.Sprintf(
		"TELEGRAM_BOT_TOKEN=%s\nTELEGRAM_CHAT_ID=%s\nSERVER_NAME=%s\n",
		strconv.Quote(cfg.BotToken),
		strconv.Quote(cfg.ChatID),
		strconv.Quote(cfg.ServerName),
	))
}

func DeployAgent(c *Client, assetsDir string, cfg AgentConfig) error {
	// Step 0: Verify connectivity and sudo access
	if _, err := c.Run("echo 'connectivity check'"); err != nil {
		return fmt.Errorf("connectivity check failed: %w", err)
	}

	if _, err := c.RunSudo("echo 'sudo check'"); err != nil {
		return fmt.Errorf("sudo access check failed: %w", err)
	}

	// Step 1: Create directory
	if _, err := c.RunSudo("mkdir -p /opt/ssh-monitor"); err != nil {
		return fmt.Errorf("failed to create /opt/ssh-monitor directory: %w", err)
	}

	monitorPath := filepath.Join(assetsDir, "monitor.sh")
	servicePath := filepath.Join(assetsDir, "ssh-monitor.service")
	pamPath := filepath.Join(assetsDir, "pam-sshd.conf")

	// Step 2: Upload monitor script
	monitorData, err := os.ReadFile(monitorPath)
	if err != nil {
		return fmt.Errorf("failed to read local monitor.sh: %w", err)
	}
	if err := c.UploadBytes(monitorData, "/opt/ssh-monitor/monitor.sh", "755"); err != nil {
		return fmt.Errorf("failed to upload monitor.sh: %w", err)
	}

	// Step 3: Upload config
	if err := c.UploadBytes(RenderAgentConfig(cfg), "/opt/ssh-monitor/config.conf", "600"); err != nil {
		return fmt.Errorf("failed to upload config.conf: %w", err)
	}

	// Step 4: Upload service file
	serviceData, err := os.ReadFile(servicePath)
	if err != nil {
		return fmt.Errorf("failed to read local ssh-monitor.service: %w", err)
	}
	if err := c.UploadBytes(serviceData, "/opt/ssh-monitor/ssh-monitor.service", "644"); err != nil {
		return fmt.Errorf("failed to upload ssh-monitor.service: %w", err)
	}

	// Step 5: Upload PAM config (reference)
	pamData, err := os.ReadFile(pamPath)
	if err != nil {
		return fmt.Errorf("failed to read local pam-sshd.conf: %w", err)
	}
	if err := c.UploadBytes(pamData, "/opt/ssh-monitor/pam-sshd.conf", "644"); err != nil {
		return fmt.Errorf("failed to upload pam-sshd.conf: %w", err)
	}

	// Step 6: Install systemd service
	if _, err := c.RunSudo("cp /opt/ssh-monitor/ssh-monitor.service /etc/systemd/system/ssh-monitor.service"); err != nil {
		return fmt.Errorf("failed to install systemd service: %w", err)
	}
	if _, err := c.RunSudo("systemctl daemon-reload"); err != nil {
		return fmt.Errorf("failed to reload systemd: %w", err)
	}

	// Step 7: Configure PAM with proper error handling
	pamLine := "session optional pam_exec.so seteuid /opt/ssh-monitor/monitor.sh"
	quotedPam := shellQuote(pamLine)

	// First check if PAM configuration already exists
	checkCmd := fmt.Sprintf("sh -c \"grep -Fq -- %s /etc/pam.d/sshd; rc=$?; printf 'EXIT:%%d' $rc; exit 0\"", quotedPam)
	out, err := c.RunSudo(checkCmd)
	if err != nil {
		return fmt.Errorf("failed to check PAM config: %w", err)
	}
	rc, err := parseGrepExit(out)
	if err != nil {
		return fmt.Errorf("failed to check PAM config: %w", err)
	}
	shouldAppend, err := pamShouldAppend(rc)
	if err != nil {
		return fmt.Errorf("failed to check PAM config: %w", err)
	}
	if shouldAppend {
		appendCmd := fmt.Sprintf("printf '%%s\\n' %s >> /etc/pam.d/sshd", quotedPam)
		if _, err := c.RunSudo(appendCmd); err != nil {
			return fmt.Errorf("failed to configure PAM: %w", err)
		}
	}

	return nil
}

func parseGrepExit(output string) (int, error) {
	out := strings.TrimSpace(output)
	if !strings.HasPrefix(out, "EXIT:") {
		return 0, fmt.Errorf("unexpected output: %q", out)
	}
	rcRaw := strings.TrimPrefix(out, "EXIT:")
	rc, err := strconv.Atoi(rcRaw)
	if err != nil {
		return 0, fmt.Errorf("invalid exit code: %w", err)
	}
	return rc, nil
}

func pamShouldAppend(exitCode int) (bool, error) {
	switch exitCode {
	case 0:
		return false, nil
	case 1:
		return true, nil
	default:
		return false, fmt.Errorf("grep exit code %d", exitCode)
	}
}
