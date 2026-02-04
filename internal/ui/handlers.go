package ui

import (
	"fmt"
	"strings"

	"github.com/atotto/clipboard"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/huh"

	"github.com/DementevVV/sshwatch/internal/db"
	"github.com/DementevVV/sshwatch/internal/ssh"
	"github.com/DementevVV/sshwatch/internal/telegram"
)

// updateForm handles updates for add/edit server forms
func (m model) updateForm(msg tea.Msg) (tea.Model, tea.Cmd) {
	// Handle escape key to cancel form
	if key, ok := msg.(tea.KeyMsg); ok {
		if key.String() == "esc" {
			m.form.reset()
			m.state = stateList
			m.editingID = 0
			m.statusMsg = ""
			return m, nil
		}
	}

	// Update the huh form
	form, cmd := m.form.form.Update(msg)
	if f, ok := form.(*huh.Form); ok {
		m.form.form = f
	}

	// Check if form is completed
	if m.form.form.State == huh.StateCompleted {
		input, err := m.form.values()
		if err != nil {
			m.statusMsg = err.Error()
			m.form.reset()
			return m, nil
		}
		if m.state == stateAddServer {
			if err := m.addServer(input); err != nil {
				m.statusMsg = err.Error()
				m.form.reset()
				return m, nil
			}
			m.statusMsg = "server added"
		} else {
			if err := m.updateServer(input); err != nil {
				m.statusMsg = err.Error()
				m.form.reset()
				return m, nil
			}
			m.statusMsg = "server updated"
		}
		m.form.reset()
		m.state = stateList
		m.editingID = 0
		if err := m.reloadServers(); err != nil {
			m.statusMsg = "saved but reload failed: " + err.Error()
		}
		return m, nil
	}

	// Check if form was aborted
	if m.form.form.State == huh.StateAborted {
		m.form.reset()
		m.state = stateList
		m.editingID = 0
		m.statusMsg = ""
		return m, nil
	}

	return m, cmd
}

// updateMenu handles updates for server menu
func (m model) updateMenu(msg tea.Msg) (tea.Model, tea.Cmd) {
	if m.hostKeyPrompt {
		if key, ok := msg.(tea.KeyMsg); ok {
			switch key.String() {
			case "t", "y":
				if m.hostKeyInfo != nil {
					if err := ssh.TrustHostKey(*m.hostKeyInfo); err != nil {
						m.hostKeyPrompt = false
						m.hostKeyInfo = nil
						m.lastStatus = "Failed to trust host key: " + err.Error()
						return m, nil
					}
				}
				action := m.hostKeyAction
				serverID := m.hostKeyServerID
				m.hostKeyPrompt = false
				m.hostKeyInfo = nil
				m.hostKeyAction = 0
				m.hostKeyServerID = 0
				m.hostKeyNotice = ""
				m.loading = true
				return m, tea.Batch(m.spin.Tick, runAction(func() actionResultMsg {
					return runActionKind(action, m.db, m.encryptor, serverID)
				}))
			case "c":
				if m.hostKeyInfo != nil {
					if err := clipboard.WriteAll(m.hostKeyInfo.Fingerprint); err != nil {
						m.hostKeyNotice = "Failed to copy fingerprint"
					} else {
						m.hostKeyNotice = "Fingerprint copied to clipboard"
					}
				}
				return m, nil
			case "n", "esc":
				m.hostKeyPrompt = false
				m.hostKeyInfo = nil
				m.hostKeyAction = 0
				m.hostKeyServerID = 0
				m.hostKeyNotice = ""
				m.lastStatus = "Host key not trusted"
				return m, nil
			}
		}
		return m, nil
	}

	if m.loading {
		var cmd tea.Cmd
		m.spin, cmd = m.spin.Update(msg)
		return m, cmd
	}

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "d":
			m.loading = true
			m.loadingLabel = "Deploying agent..."
			return m, tea.Batch(m.spin.Tick, runAction(func() actionResultMsg {
				return deployAction(m.db, m.encryptor, m.menuServerID)
			}))
		case "r":
			m.loading = true
			m.loadingLabel = "Removing agent..."
			return m, tea.Batch(m.spin.Tick, runAction(func() actionResultMsg {
				return removeAgentAction(m.db, m.encryptor, m.menuServerID)
			}))
		case "e":
			m.loading = true
			m.loadingLabel = "Enabling agent..."
			return m, tea.Batch(m.spin.Tick, runAction(func() actionResultMsg {
				return enableAction(m.db, m.encryptor, m.menuServerID)
			}))
		case "x":
			m.loading = true
			m.loadingLabel = "Disabling agent..."
			return m, tea.Batch(m.spin.Tick, runAction(func() actionResultMsg {
				return disableAction(m.db, m.encryptor, m.menuServerID)
			}))
		case "s":
			m.loading = true
			m.loadingLabel = "Checking status..."
			return m, tea.Batch(m.spin.Tick, runAction(func() actionResultMsg {
				return statusAction(m.db, m.encryptor, m.menuServerID)
			}))
		case "l":
			logs, err := m.db.GetLogsByServerID(m.menuServerID, 20)
			if err != nil {
				m.lastStatus = "Error: " + err.Error()
				return m, nil
			}
			if len(logs) == 0 {
				m.lastStatus = "No logs for this server"
				return m, nil
			}
			var logOutput strings.Builder
			logOutput.WriteString("Recent Activity:\n")
			for _, l := range logs {
				ts := l.Timestamp.Format("01/02 15:04")
				icon := iconCheck
				if l.Status.String == "error" {
					icon = iconCross
				}
				msg := l.Message.String
				if msg == "" {
					msg = l.Action.String
				}
				logOutput.WriteString(fmt.Sprintf("%s %s %s\n", icon, ts, msg))
			}
			m.lastStatus = logOutput.String()
			return m, nil
		case "esc":
			m.state = stateList
			m.menuServerID = 0
			m.lastStatus = ""
			return m, nil
		}
	}
	return m, nil
}

// updateSettings handles updates for settings form
func (m model) updateSettings(msg tea.Msg) (tea.Model, tea.Cmd) {
	// Handle escape key to cancel
	if key, ok := msg.(tea.KeyMsg); ok {
		switch key.String() {
		case "esc":
			m.settings.reset()
			m.state = stateList
			m.statusMsg = ""
			return m, nil
		case "t":
			// Test telegram - get current values from form data
			token, chatID, err := m.settings.values()
			if err != nil {
				m.statusMsg = err.Error()
				return m, nil
			}
			if err := m.testTelegram(token, chatID); err != nil {
				m.statusMsg = err.Error()
			} else {
				m.statusMsg = "test message sent"
			}
			return m, nil
		}
	}

	// Update the huh form
	form, cmd := m.settings.form.Update(msg)
	if f, ok := form.(*huh.Form); ok {
		m.settings.form = f
	}

	// Check if form is completed
	if m.settings.form.State == huh.StateCompleted {
		token, chatID, err := m.settings.values()
		if err != nil {
			m.statusMsg = err.Error()
			m.settings.reset()
			return m, nil
		}
		if err := m.saveSettings(token, chatID); err != nil {
			m.statusMsg = err.Error()
			m.settings.reset()
			return m, nil
		}
		m.statusMsg = "settings saved"
		m.state = stateList
		return m, nil
	}

	// Check if form was aborted
	if m.settings.form.State == huh.StateAborted {
		m.settings.reset()
		m.state = stateList
		m.statusMsg = ""
		return m, nil
	}

	return m, cmd
}

// updateLogs handles updates for logs view
func (m model) updateLogs(msg tea.Msg) (tea.Model, tea.Cmd) {
	if key, ok := msg.(tea.KeyMsg); ok {
		switch key.String() {
		case "f":
			m.cycleLogsFilter()
			return m, nil
		case "left":
			if m.logsPage > 0 {
				m.logsPage--
			}
			return m, nil
		case "right":
			if (m.logsPage+1)*m.logsPageSize < len(m.filteredLogs()) {
				m.logsPage++
			}
			return m, nil
		case "r":
			if err := m.loadLogs(); err != nil {
				m.statusMsg = err.Error()
			}
			return m, nil
		case "esc":
			m.state = stateList
			return m, nil
		}
	}
	return m, nil
}

// Helper methods

func (m *model) saveSettings(token, chatID string) error {
	// Validate Telegram credentials before saving
	if err := telegram.ValidateCredentials(token, chatID); err != nil {
		return fmt.Errorf("invalid credentials: %w", err)
	}

	if err := m.db.SetConfig("telegram_bot_token", token); err != nil {
		return err
	}
	if err := m.db.SetConfig("telegram_chat_id", chatID); err != nil {
		return err
	}
	return nil
}

func (m *model) testTelegram(token, chatID string) error {
	return telegram.SendMessage(token, chatID, "SSHWatch: test message")
}

func (m *model) loadSettings() error {
	token, _, err := m.db.GetConfig("telegram_bot_token")
	if err != nil {
		return err
	}
	chatID, _, err := m.db.GetConfig("telegram_chat_id")
	if err != nil {
		return err
	}
	m.settings.reset()
	m.settings.setValues(token, chatID)
	return nil
}

func (m *model) loadLogs() error {
	logs, err := m.db.GetRecentLogs(100)
	if err != nil {
		return err
	}
	m.logs = logs
	m.logsPage = 0
	return nil
}

func (m *model) cycleLogsFilter() {
	switch m.logsFilter {
	case "all":
		m.logsFilter = "success"
	case "success":
		m.logsFilter = "error"
	case "error":
		m.logsFilter = "all"
	}
	m.logsPage = 0
}

func (m model) filteredLogs() []db.LogEntry {
	if m.logsFilter == "all" {
		return m.logs
	}
	var filtered []db.LogEntry
	for _, l := range m.logs {
		if m.logsFilter == "error" && l.Status.String == "error" {
			filtered = append(filtered, l)
		}
		if m.logsFilter == "success" && l.Status.String == "success" {
			filtered = append(filtered, l)
		}
	}
	return filtered
}
