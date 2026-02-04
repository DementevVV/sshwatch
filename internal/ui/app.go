package ui

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/bubbles/cursor"
	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/DementevVV/sshwatch/internal/crypto"
	"github.com/DementevVV/sshwatch/internal/db"
	"github.com/DementevVV/sshwatch/internal/ssh"
)

const appVersion = "v1.0.0"

type viewState int

const (
	stateWelcome viewState = iota
	stateList
	stateAddServer
	stateEditServer
	stateServerMenu
	stateSettings
	stateLogs
)

type model struct {
	list          list.Model
	form          serverForm
	state         viewState
	statusMsg     string
	editingID     int64
	deleteID      int64
	deleteName    string
	deletePending bool
	menuServerID  int64
	lastStatus    string
	settings      settingsForm
	loading       bool
	loadingLabel  string
	spin          spinner.Model

	hostKeyPrompt   bool
	hostKeyInfo     *ssh.HostKeyInfo
	hostKeyAction   actionKind
	hostKeyServerID int64
	hostKeyNotice   string

	db        *db.DB
	encryptor *crypto.Encryptor

	allItems     []ServerItem
	searchInput  textinput.Model
	searchActive bool

	logs         []db.LogEntry
	logsFilter   string
	logsPage     int
	logsPageSize int

	width  int
	height int
}

type ServerInput struct {
	Name     string
	IP       string
	Port     int
	Username string
	Password string
}

type errMsg struct{ err error }

func (e errMsg) Error() string { return e.err.Error() }

var errNameExists = errors.New("server name already exists")

// actionResultMsg and actionKind are defined in actions.go

func NewModel(database *db.DB, enc *crypto.Encryptor) (model, error) {
	items, err := loadServerItems(database)
	if err != nil {
		return model{}, err
	}
	l := NewServerList(items, 0, 0)
	search := textinput.New()
	search.Placeholder = "Search servers..."
	search.PlaceholderStyle = lipgloss.NewStyle().Foreground(colorTextSubtle).Italic(true)
	search.Prompt = ""
	search.TextStyle = lipgloss.NewStyle().Foreground(colorText)
	search.Cursor.Style = lipgloss.NewStyle().Foreground(colorPrimary)
	search.Cursor.SetMode(cursor.CursorBlink) // Мигающий курсор для лучшей видимости
	return model{
		list:         l,
		form:         newServerForm(),
		settings:     newSettingsForm(),
		state:        stateWelcome,
		spin:         newSpinner(),
		db:           database,
		encryptor:    enc,
		allItems:     items,
		searchInput:  search,
		logsFilter:   "all",
		logsPageSize: 10,
	}, nil
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case errMsg:
		m.statusMsg = msg.Error()
		return m, nil
	case actionResultMsg:
		m.loading = false
		m.loadingLabel = ""
		if msg.hostKeyInfo != nil {
			m.hostKeyPrompt = true
			m.hostKeyInfo = msg.hostKeyInfo
			m.hostKeyAction = msg.action
			m.hostKeyServerID = msg.serverID
			m.lastStatus = ""
			return m, nil
		}
		if msg.err != nil {
			m.lastStatus = msg.err.Error()
		} else {
			m.lastStatus = msg.status
		}
		if msg.reload {
			if err := m.reloadServers(); err != nil {
				m.statusMsg = "reload failed: " + err.Error()
			}
		}
		return m, nil
	}

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.list.SetSize(msg.Width, msg.Height-2)
	case tea.KeyMsg:
		if !(m.state == stateList && m.searchActive) {
			switch msg.String() {
			case "q", "ctrl+c":
				return m, tea.Quit
			case "enter":
				if m.state == stateWelcome {
					m.state = stateList
					return m, nil
				}
			case "a":
				if m.state == stateList {
					m.form.reset()
					m.state = stateAddServer
					return m, m.form.form.Init()
				}
			case "s":
				if m.state == stateList {
					if err := m.loadSettings(); err != nil {
						m.statusMsg = err.Error()
						return m, nil
					}
					m.state = stateSettings
					return m, m.settings.form.Init()
				}
			case "l":
				if m.state == stateList {
					if err := m.loadLogs(); err != nil {
						m.statusMsg = err.Error()
						return m, nil
					}
					m.state = stateLogs
					return m, nil
				}
			case "e":
				if m.state == stateList {
					if err := m.beginEdit(); err != nil {
						m.statusMsg = err.Error()
						return m, nil
					}
					return m, m.form.form.Init()
				}
			case "esc":
				if m.state == stateAddServer {
					m.state = stateList
					m.form.reset()
					m.statusMsg = ""
					return m, nil
				}
				if m.state == stateEditServer {
					m.state = stateList
					m.form.reset()
					m.statusMsg = ""
					m.editingID = 0
					return m, nil
				}
				if m.state == stateServerMenu {
					if m.hostKeyPrompt {
						m.hostKeyPrompt = false
						m.hostKeyInfo = nil
						m.hostKeyAction = 0
						m.hostKeyServerID = 0
						m.lastStatus = "Host key not trusted"
						return m, nil
					}
					m.state = stateList
					m.menuServerID = 0
					m.lastStatus = ""
					return m, nil
				}
				if m.state == stateSettings {
					m.state = stateList
					m.settings.reset()
					return m, nil
				}
				if m.state == stateList && m.deletePending {
					m.deletePending = false
					m.deleteID = 0
					m.deleteName = ""
					return m, nil
				}
			}
		}
	}

	switch m.state {
	case stateWelcome:
		return m, nil
	case stateList:
		if m.searchActive {
			if key, ok := msg.(tea.KeyMsg); ok {
				switch key.String() {
				case "esc":
					if m.searchInput.Value() != "" {
						m.searchInput.SetValue("")
						m.applySearchFilter()
					} else {
						m.searchActive = false
						m.searchInput.Blur()
					}
					return m, nil
				case "enter":
					m.searchActive = false
					m.searchInput.Blur()
					return m, nil
				}
			}
			var cmd tea.Cmd
			m.searchInput, cmd = m.searchInput.Update(msg)
			m.applySearchFilter()
			return m, cmd
		}
		if msg, ok := msg.(tea.KeyMsg); ok {
			switch msg.String() {
			case "enter":
				if m.deletePending {
					return m, nil
				}
				if err := m.openServerMenu(); err != nil {
					m.statusMsg = err.Error()
				}
				return m, nil
			case "/", "f", "ctrl+f":
				m.searchActive = true
				m.searchInput.Focus()
				return m, textinput.Blink
			case "d":
				if m.deletePending {
					return m, nil
				}
				if item := m.selectedItem(); item != nil {
					m.deletePending = true
					m.deleteID = item.ID
					m.deleteName = item.Name
				}
				return m, nil
			case "y":
				if m.deletePending {
					if err := m.db.DeleteServerByID(m.deleteID); err != nil {
						m.statusMsg = err.Error()
					} else {
						m.statusMsg = "server deleted"
						if err := m.reloadServers(); err != nil {
							m.statusMsg = "deleted but reload failed: " + err.Error()
						}
					}
					m.deletePending = false
					m.deleteID = 0
					m.deleteName = ""
				}
				return m, nil
			case "n":
				if m.deletePending {
					m.deletePending = false
					m.deleteID = 0
					m.deleteName = ""
					return m, nil
				}
			}
		}
		updated, cmd := m.list.Update(msg)
		m.list = updated
		return m, cmd
	case stateAddServer:
		return m.updateForm(msg)
	case stateEditServer:
		return m.updateForm(msg)
	case stateServerMenu:
		return m.updateMenu(msg)
	case stateSettings:
		return m.updateSettings(msg)
	case stateLogs:
		return m.updateLogs(msg)
	default:
		return m, nil
	}
}

// View is in views.go

func Start(ctx context.Context, opts ...tea.ProgramOption) error {
	database, enc, err := openAppDB()
	if err != nil {
		return err
	}
	defer func() { _ = database.Close() }()

	m, err := NewModel(database, enc)
	if err != nil {
		return err
	}
	programOpts := append([]tea.ProgramOption{tea.WithContext(ctx)}, opts...)
	p := tea.NewProgram(m, programOpts...)
	if _, err := p.Run(); err != nil {
		return err
	}
	return nil
}

func MustStart(ctx context.Context) {
	if err := Start(ctx); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// View functions are in views.go
// Handler functions are in handlers.go

func (m *model) addServer(input ServerInput) error {
	if existing, err := m.db.GetServerByName(input.Name); err == nil && existing != nil {
		return errNameExists
	}
	encrypted, err := m.encryptor.Encrypt(input.Password)
	if err != nil {
		return err
	}
	s := &db.Server{
		Name:              input.Name,
		IPAddress:         input.IP,
		Port:              input.Port,
		Username:          input.Username,
		PasswordEncrypted: encrypted,
	}
	return m.db.AddServer(s)
}

func (m *model) updateServer(input ServerInput) error {
	if existing, err := m.db.GetServerByName(input.Name); err == nil && existing != nil && existing.ID != m.editingID {
		return errNameExists
	}
	current, err := m.db.GetServerByID(m.editingID)
	if err != nil {
		return err
	}
	encrypted, err := m.encryptor.Encrypt(input.Password)
	if err != nil {
		return err
	}
	current.Name = input.Name
	current.IPAddress = input.IP
	current.Port = input.Port
	current.Username = input.Username
	current.PasswordEncrypted = encrypted
	return m.db.UpdateServer(current)
}

func (m *model) reloadServers() error {
	items, err := loadServerItems(m.db)
	if err != nil {
		return err
	}
	m.allItems = items
	if strings.TrimSpace(m.searchInput.Value()) == "" {
		m.list.SetItems(itemsToList(items))
	} else {
		m.applySearchFilter()
	}
	return nil
}

func loadServerItems(database *db.DB) ([]ServerItem, error) {
	servers, err := database.ListServers()
	if err != nil {
		return nil, err
	}
	items := make([]ServerItem, 0, len(servers))
	for _, srv := range servers {
		items = append(items, ServerItem{
			ID:        srv.ID,
			Name:      srv.Name,
			IP:        srv.IPAddress,
			Port:      srv.Port,
			Enabled:   srv.AgentEnabled,
			Installed: srv.AgentInstalled,
		})
	}
	return items, nil
}

func itemsToList(items []ServerItem) []list.Item {
	listItems := make([]list.Item, 0, len(items))
	for _, it := range items {
		listItems = append(listItems, it)
	}
	return listItems
}

func (m *model) applySearchFilter() {
	query := strings.TrimSpace(m.searchInput.Value())
	if query == "" {
		m.list.SetItems(itemsToList(m.allItems))
		return
	}
	query = strings.ToLower(query)
	filtered := make([]ServerItem, 0, len(m.allItems))
	for _, it := range m.allItems {
		if strings.Contains(strings.ToLower(it.Name), query) ||
			strings.Contains(strings.ToLower(it.IP), query) {
			filtered = append(filtered, it)
		}
	}
	m.list.SetItems(itemsToList(filtered))
}

// View helper functions are in views.go

func openAppDB() (*db.DB, *crypto.Encryptor, error) {
	dbPath := filepath.Join(".", "ssh-notification.db")
	database, err := db.Open(dbPath)
	if err != nil {
		return nil, nil, err
	}
	key, ok, err := database.GetConfig("encryption_key")
	if err != nil {
		_ = database.Close()
		return nil, nil, err
	}
	if !ok {
		generated, err := crypto.GenerateKey()
		if err != nil {
			_ = database.Close()
			return nil, nil, err
		}
		if err := database.SetConfig("encryption_key", generated); err != nil {
			_ = database.Close()
			return nil, nil, err
		}
		key = generated
	}
	enc, err := crypto.NewEncryptor(key)
	if err != nil {
		_ = database.Close()
		return nil, nil, err
	}
	return database, enc, nil
}

func (m *model) beginEdit() error {
	item := m.selectedItem()
	if item == nil {
		return fmt.Errorf("no server selected")
	}
	srv, err := m.db.GetServerByID(item.ID)
	if err != nil {
		return err
	}
	password, err := m.encryptor.Decrypt(srv.PasswordEncrypted)
	if err != nil {
		password = ""
	}
	m.form.reset()
	m.form.setValues(ServerInput{
		Name:     srv.Name,
		IP:       srv.IPAddress,
		Port:     srv.Port,
		Username: srv.Username,
		Password: password,
	})
	m.editingID = srv.ID
	m.state = stateEditServer
	return nil
}

func (m *model) selectedItem() *ServerItem {
	item := m.list.SelectedItem()
	if item == nil {
		return nil
	}
	it, ok := item.(ServerItem)
	if !ok {
		return nil
	}
	return &it
}

func (m *model) openServerMenu() error {
	item := m.selectedItem()
	if item == nil {
		return fmt.Errorf("no server selected")
	}
	m.menuServerID = item.ID
	m.lastStatus = ""
	m.state = stateServerMenu
	return nil
}

// menuView, updateMenu, updateSettings, updateLogs are in handlers.go and views.go
// Action functions are in actions.go
