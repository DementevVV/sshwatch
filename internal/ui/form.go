package ui

import (
	"errors"
	"strconv"

	"github.com/charmbracelet/huh"
	"github.com/charmbracelet/lipgloss"
)

// ServerFormData holds the form field values
type ServerFormData struct {
	Name     string
	IP       string
	Port     string
	Username string
	Password string
}

// serverForm wraps huh.Form for server add/edit
type serverForm struct {
	form  *huh.Form
	data  ServerFormData
	width int
}

func newServerForm() serverForm {
	sf := serverForm{
		data: ServerFormData{
			Port: "22",
		},
		width: 50, // default width
	}
	sf.form = sf.createForm()
	return sf
}

func (sf *serverForm) SetWidth(w int) {
	sf.width = w
	sf.form = sf.form.WithWidth(w)
}

func (sf *serverForm) createForm() *huh.Form {
	theme := createFormTheme()

	return huh.NewForm(
		huh.NewGroup(
			huh.NewInput().
				Key("name").
				Title("Server Name").
				Description("A friendly name for this server").
				Placeholder("my-server").
				Value(&sf.data.Name).
				Validate(func(s string) error {
					if s == "" {
						return errors.New("name is required")
					}
					return nil
				}),

			huh.NewInput().
				Key("ip").
				Title("IP Address").
				Description("Server IP or hostname").
				Placeholder("192.168.1.100").
				Value(&sf.data.IP).
				Validate(func(s string) error {
					if s == "" {
						return errors.New("IP address is required")
					}
					return nil
				}),

			huh.NewInput().
				Key("port").
				Title("SSH Port").
				Description("Usually 22").
				Placeholder("22").
				Value(&sf.data.Port).
				Validate(func(s string) error {
					if s == "" {
						return errors.New("port is required")
					}
					port, err := strconv.Atoi(s)
					if err != nil || port < 1 || port > 65535 {
						return errors.New("port must be between 1 and 65535")
					}
					return nil
				}),

			huh.NewInput().
				Key("username").
				Title("Username").
				Description("SSH login username").
				Placeholder("root").
				Value(&sf.data.Username).
				Validate(func(s string) error {
					if s == "" {
						return errors.New("username is required")
					}
					return nil
				}),

			huh.NewInput().
				Key("password").
				Title("Password").
				Description("SSH password (stored encrypted)").
				Placeholder("••••••••").
				EchoMode(huh.EchoModePassword).
				Value(&sf.data.Password).
				Validate(func(s string) error {
					if s == "" {
						return errors.New("password is required")
					}
					return nil
				}),
		),
	).WithTheme(theme).WithShowHelp(true).WithShowErrors(true)
}

func (sf *serverForm) values() (ServerInput, error) {
	// Manual validation for immediate feedback
	if sf.data.Name == "" {
		return ServerInput{}, errors.New("name is required")
	}
	if sf.data.IP == "" {
		return ServerInput{}, errors.New("IP address is required")
	}
	port, err := strconv.Atoi(sf.data.Port)
	if err != nil || port < 1 || port > 65535 {
		return ServerInput{}, errors.New("port must be between 1 and 65535")
	}
	if sf.data.Username == "" {
		return ServerInput{}, errors.New("username is required")
	}
	if sf.data.Password == "" {
		return ServerInput{}, errors.New("password is required")
	}

	return ServerInput{
		Name:     sf.data.Name,
		IP:       sf.data.IP,
		Port:     port,
		Username: sf.data.Username,
		Password: sf.data.Password,
	}, nil
}

func (sf *serverForm) reset() {
	sf.data = ServerFormData{
		Port: "22",
	}
	sf.form = sf.createForm()
}

func (sf *serverForm) setValues(input ServerInput) {
	sf.data = ServerFormData{
		Name:     input.Name,
		IP:       input.IP,
		Port:     strconv.Itoa(input.Port),
		Username: input.Username,
		Password: input.Password,
	}
	sf.form = sf.createForm()
}

func (sf *serverForm) GetForm() *huh.Form {
	return sf.form
}

func (sf *serverForm) View() string {
	return sf.form.View()
}

// createFormTheme creates a custom theme matching the app's style
func createFormTheme() *huh.Theme {
	t := huh.ThemeCharm()

	// Customize colors to match our palette
	t.Focused.Title = lipgloss.NewStyle().
		Foreground(colorPrimary).
		Bold(true)

	t.Focused.Description = lipgloss.NewStyle().
		Foreground(colorTextMuted).
		Italic(true)

	t.Focused.TextInput.Cursor = lipgloss.NewStyle().
		Foreground(colorPrimary)

	t.Focused.TextInput.Placeholder = lipgloss.NewStyle().
		Foreground(colorTextSubtle).
		Italic(true)

	t.Focused.TextInput.Text = lipgloss.NewStyle().
		Foreground(colorText)

	t.Focused.Base = lipgloss.NewStyle().
		Padding(0, 1).
		BorderForeground(colorPrimary)

	t.Focused.ErrorMessage = lipgloss.NewStyle().
		Foreground(colorError).
		Bold(true)

	t.Focused.ErrorIndicator = lipgloss.NewStyle().
		Foreground(colorError)

	// Blurred (unfocused) styles - must have same padding as focused
	t.Blurred.Base = lipgloss.NewStyle().
		Padding(0, 1)

	t.Blurred.Title = lipgloss.NewStyle().
		Foreground(colorTextDim)

	t.Blurred.Description = lipgloss.NewStyle().
		Foreground(colorTextSubtle).
		Italic(true)

	t.Blurred.TextInput.Text = lipgloss.NewStyle().
		Foreground(colorTextDim)

	t.Blurred.TextInput.Placeholder = lipgloss.NewStyle().
		Foreground(colorTextSubtle)

	// Help styles
	t.Help.ShortKey = lipgloss.NewStyle().
		Foreground(colorPrimaryLight).
		Bold(true)

	t.Help.ShortDesc = lipgloss.NewStyle().
		Foreground(colorTextMuted)

	t.Help.ShortSeparator = lipgloss.NewStyle().
		Foreground(colorTextSubtle)

	return t
}
