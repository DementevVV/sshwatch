package ui

import (
	"fmt"
	"path/filepath"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/DementevVV/sshwatch/internal/crypto"
	"github.com/DementevVV/sshwatch/internal/db"
	"github.com/DementevVV/sshwatch/internal/ssh"
)

// actionKind represents the type of SSH action
type actionKind int

const (
	actionDeploy actionKind = iota
	actionRemove
	actionEnable
	actionDisable
	actionStatus
)

// actionResultMsg is returned after an async action completes
type actionResultMsg struct {
	status string
	err    error
	reload bool

	action      actionKind
	serverID    int64
	hostKeyInfo *ssh.HostKeyInfo
}

// runAction wraps a function as a tea.Cmd
func runAction(fn func() actionResultMsg) tea.Cmd {
	return func() tea.Msg {
		return fn()
	}
}

// runActionKind dispatches to the appropriate action function
func runActionKind(kind actionKind, database *db.DB, enc *crypto.Encryptor, serverID int64) actionResultMsg {
	switch kind {
	case actionDeploy:
		return deployAction(database, enc, serverID)
	case actionRemove:
		return removeAgentAction(database, enc, serverID)
	case actionEnable:
		return enableAction(database, enc, serverID)
	case actionDisable:
		return disableAction(database, enc, serverID)
	case actionStatus:
		return statusAction(database, enc, serverID)
	default:
		return actionResultMsg{err: fmt.Errorf("unknown action")}
	}
}

func deployAction(database *db.DB, enc *crypto.Encryptor, serverID int64) actionResultMsg {
	srv, password, err := selectedServerForSSH(database, enc, serverID)
	if err != nil {
		logError(database, serverID, "deploy", err)
		return actionResultMsg{err: err, action: actionDeploy, serverID: serverID}
	}
	token, chatID, err := telegramConfig(database)
	if err != nil {
		logError(database, serverID, "deploy", err)
		return actionResultMsg{err: err, action: actionDeploy, serverID: serverID}
	}
	if token == "" || chatID == "" {
		err := fmt.Errorf("telegram bot token/chat id not configured")
		logError(database, serverID, "deploy", err)
		return actionResultMsg{err: err, action: actionDeploy, serverID: serverID}
	}
	client := ssh.NewClient(srv.Username, password, srv.IPAddress, srv.Port)
	if err := client.Connect(); err != nil {
		if info, ok := ssh.IsHostKeyError(err); ok && !info.IsMismatch {
			return actionResultMsg{hostKeyInfo: info, action: actionDeploy, serverID: serverID}
		}
		connectErr := fmt.Errorf("SSH connection failed: %w", err)
		logError(database, serverID, "deploy", connectErr)
		return actionResultMsg{err: connectErr, action: actionDeploy, serverID: serverID}
	}
	defer func() { _ = client.Close() }()

	assetsDir := filepath.Join("assets", "agent")
	if err := ssh.DeployAgent(client, assetsDir, ssh.AgentConfig{
		ServerName: srv.Name,
		BotToken:   token,
		ChatID:     chatID,
	}); err != nil {
		logError(database, serverID, "deploy", err)
		return actionResultMsg{err: err, action: actionDeploy, serverID: serverID}
	}
	srv.AgentInstalled = true
	if err := database.UpdateServer(srv); err != nil {
		logError(database, serverID, "deploy", err)
		return actionResultMsg{err: err, action: actionDeploy, serverID: serverID}
	}
	logSuccess(database, serverID, "deploy", "agent deployed successfully")
	return actionResultMsg{status: "agent deployed", reload: true, action: actionDeploy, serverID: serverID}
}

func enableAction(database *db.DB, enc *crypto.Encryptor, serverID int64) actionResultMsg {
	srv, password, err := selectedServerForSSH(database, enc, serverID)
	if err != nil {
		logError(database, serverID, "enable", err)
		return actionResultMsg{err: err, action: actionEnable, serverID: serverID}
	}
	client := ssh.NewClient(srv.Username, password, srv.IPAddress, srv.Port)
	if err := client.Connect(); err != nil {
		if info, ok := ssh.IsHostKeyError(err); ok && !info.IsMismatch {
			return actionResultMsg{hostKeyInfo: info, action: actionEnable, serverID: serverID}
		}
		connectErr := fmt.Errorf("SSH connection failed: %w", err)
		logError(database, serverID, "enable", connectErr)
		return actionResultMsg{err: connectErr, action: actionEnable, serverID: serverID}
	}
	defer func() { _ = client.Close() }()
	if err := ssh.EnableAgent(client); err != nil {
		logError(database, serverID, "enable", err)
		return actionResultMsg{err: err, action: actionEnable, serverID: serverID}
	}
	srv.AgentEnabled = true
	if err := database.UpdateServer(srv); err != nil {
		logError(database, serverID, "enable", err)
		return actionResultMsg{err: err, action: actionEnable, serverID: serverID}
	}
	logSuccess(database, serverID, "enable", "agent enabled successfully")
	return actionResultMsg{status: "agent enabled", reload: true, action: actionEnable, serverID: serverID}
}

func disableAction(database *db.DB, enc *crypto.Encryptor, serverID int64) actionResultMsg {
	srv, password, err := selectedServerForSSH(database, enc, serverID)
	if err != nil {
		logError(database, serverID, "disable", err)
		return actionResultMsg{err: err, action: actionDisable, serverID: serverID}
	}
	client := ssh.NewClient(srv.Username, password, srv.IPAddress, srv.Port)
	if err := client.Connect(); err != nil {
		if info, ok := ssh.IsHostKeyError(err); ok && !info.IsMismatch {
			return actionResultMsg{hostKeyInfo: info, action: actionDisable, serverID: serverID}
		}
		connectErr := fmt.Errorf("SSH connection failed: %w", err)
		logError(database, serverID, "disable", connectErr)
		return actionResultMsg{err: connectErr, action: actionDisable, serverID: serverID}
	}
	defer func() { _ = client.Close() }()
	if err := ssh.DisableAgent(client); err != nil {
		logError(database, serverID, "disable", err)
		return actionResultMsg{err: err, action: actionDisable, serverID: serverID}
	}
	srv.AgentEnabled = false
	if err := database.UpdateServer(srv); err != nil {
		logError(database, serverID, "disable", err)
		return actionResultMsg{err: err, action: actionDisable, serverID: serverID}
	}
	logSuccess(database, serverID, "disable", "agent disabled successfully")
	return actionResultMsg{status: "agent disabled", reload: true, action: actionDisable, serverID: serverID}
}

func statusAction(database *db.DB, enc *crypto.Encryptor, serverID int64) actionResultMsg {
	srv, password, err := selectedServerForSSH(database, enc, serverID)
	if err != nil {
		logError(database, serverID, "status", err)
		return actionResultMsg{err: err, action: actionStatus, serverID: serverID}
	}
	client := ssh.NewClient(srv.Username, password, srv.IPAddress, srv.Port)
	if err := client.Connect(); err != nil {
		if info, ok := ssh.IsHostKeyError(err); ok && !info.IsMismatch {
			return actionResultMsg{hostKeyInfo: info, action: actionStatus, serverID: serverID}
		}
		connectErr := fmt.Errorf("SSH connection failed: %w", err)
		logError(database, serverID, "status", connectErr)
		return actionResultMsg{err: connectErr, action: actionStatus, serverID: serverID}
	}
	defer func() { _ = client.Close() }()
	status, err := ssh.AgentStatus(client)
	if err != nil {
		// For status check, we return the output even with error
		logError(database, serverID, "status", err)
		return actionResultMsg{status: status, err: nil, action: actionStatus, serverID: serverID}
	}
	return actionResultMsg{status: status, action: actionStatus, serverID: serverID}
}

func removeAgentAction(database *db.DB, enc *crypto.Encryptor, serverID int64) actionResultMsg {
	srv, password, err := selectedServerForSSH(database, enc, serverID)
	if err != nil {
		logError(database, serverID, "remove", err)
		return actionResultMsg{err: err, action: actionRemove, serverID: serverID}
	}
	client := ssh.NewClient(srv.Username, password, srv.IPAddress, srv.Port)
	if err := client.Connect(); err != nil {
		if info, ok := ssh.IsHostKeyError(err); ok && !info.IsMismatch {
			return actionResultMsg{hostKeyInfo: info, action: actionRemove, serverID: serverID}
		}
		connectErr := fmt.Errorf("SSH connection failed: %w", err)
		logError(database, serverID, "remove", connectErr)
		return actionResultMsg{err: connectErr, action: actionRemove, serverID: serverID}
	}
	defer func() { _ = client.Close() }()
	if err := ssh.RemoveAgent(client); err != nil {
		logError(database, serverID, "remove", err)
		return actionResultMsg{err: err, action: actionRemove, serverID: serverID}
	}
	srv.AgentInstalled = false
	srv.AgentEnabled = false
	if err := database.UpdateServer(srv); err != nil {
		logError(database, serverID, "remove", err)
		return actionResultMsg{err: err, action: actionRemove, serverID: serverID}
	}
	logSuccess(database, serverID, "remove", "agent removed successfully")
	return actionResultMsg{status: "agent removed", reload: true, action: actionRemove, serverID: serverID}
}

// Helper functions

func selectedServerForSSH(database *db.DB, enc *crypto.Encryptor, serverID int64) (*db.Server, string, error) {
	if serverID == 0 {
		return nil, "", fmt.Errorf("no server selected")
	}
	srv, err := database.GetServerByID(serverID)
	if err != nil {
		return nil, "", err
	}
	password, err := enc.Decrypt(srv.PasswordEncrypted)
	if err != nil {
		return nil, "", fmt.Errorf("failed to decrypt password")
	}
	return srv, password, nil
}

func telegramConfig(database *db.DB) (string, string, error) {
	token, _, err := database.GetConfig("telegram_bot_token")
	if err != nil {
		return "", "", err
	}
	chatID, _, err := database.GetConfig("telegram_chat_id")
	if err != nil {
		return "", "", err
	}
	return token, chatID, nil
}

// logError logs an error to the database
func logError(database *db.DB, serverID int64, action string, err error) {
	_ = database.AddLog(serverID, action, "error", err.Error())
}

// logSuccess logs a success message to the database
func logSuccess(database *db.DB, serverID int64, action, message string) {
	_ = database.AddLog(serverID, action, "success", message)
}

func newSpinner() spinner.Model {
	s := spinner.New()
	s.Spinner = spinner.Spinner{
		Frames: []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"},
		FPS:    time.Millisecond * 80,
	}
	s.Style = styleSpinner
	return s
}
