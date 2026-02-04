package ssh

import "fmt"

func EnableAgent(c *Client) error {
	_, err := c.RunSudo("systemctl enable --now ssh-monitor.service")
	return err
}

func DisableAgent(c *Client) error {
	_, err := c.RunSudo("systemctl disable --now ssh-monitor.service")
	return err
}

func AgentStatus(c *Client) (string, error) {
	return c.Run("systemctl status ssh-monitor.service --no-pager")
}

func RemoveAgent(c *Client) error {
	// Stop and disable the service first
	_, _ = c.RunSudo("systemctl stop ssh-monitor.service")
	_, _ = c.RunSudo("systemctl disable ssh-monitor.service")

	// Remove systemd service file
	_, _ = c.RunSudo("rm -f /etc/systemd/system/ssh-monitor.service")
	_, _ = c.RunSudo("systemctl daemon-reload")

	// Remove PAM hook line from /etc/pam.d/sshd
	pamLine := "session optional pam_exec.so seteuid /opt/ssh-monitor/monitor.sh"
	sedScript := fmt.Sprintf("\\#%s#d", pamLine)
	_, _ = c.RunSudo(fmt.Sprintf("sed -i %s /etc/pam.d/sshd", shellQuote(sedScript)))

	// Remove the agent directory
	_, err := c.RunSudo("rm -rf /opt/ssh-monitor")
	return err
}
