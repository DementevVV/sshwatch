package ui

import (
	"errors"

	"github.com/charmbracelet/huh"
	"github.com/charmbracelet/lipgloss"
)

// SettingsFormData holds the settings form field values
type SettingsFormData struct {
	Token  string
	ChatID string
}

// settingsForm wraps huh.Form for Telegram settings
type settingsForm struct {
	form  *huh.Form
	data  SettingsFormData
	width int
}

func newSettingsForm() settingsForm {
	sf := settingsForm{
		width: 50, // default width
	}
	sf.form = sf.createForm()
	return sf
}

func (sf *settingsForm) SetWidth(w int) {
	sf.width = w
	sf.form = sf.form.WithWidth(w)
}

func (sf *settingsForm) createForm() *huh.Form {
	theme := createSettingsTheme()

	return huh.NewForm(
		huh.NewGroup(
			huh.NewInput().
				Key("token").
				Title("🤖 Bot Token").
				Description("Get from @BotFather on Telegram").
				Placeholder("123456789:ABCdef...").
				EchoMode(huh.EchoModePassword).
				Value(&sf.data.Token).
				Validate(func(s string) error {
					if s == "" {
						return errors.New("bot token is required")
					}
					return nil
				}),

			huh.NewInput().
				Key("chatid").
				Title("💬 Chat ID").
				Description("Your Telegram chat/channel ID").
				Placeholder("-1001234567890").
				Value(&sf.data.ChatID).
				Validate(func(s string) error {
					if s == "" {
						return errors.New("chat ID is required")
					}
					return nil
				}),
		),
	).WithTheme(theme).WithShowHelp(true).WithShowErrors(true)
}

func (sf *settingsForm) values() (string, string, error) {
	if sf.data.Token == "" {
		return "", "", errors.New("bot token is required")
	}
	if sf.data.ChatID == "" {
		return "", "", errors.New("chat ID is required")
	}
	return sf.data.Token, sf.data.ChatID, nil
}

func (sf *settingsForm) reset() {
	sf.data = SettingsFormData{}
	sf.form = sf.createForm()
}

func (sf *settingsForm) setValues(token, chatID string) {
	sf.data = SettingsFormData{
		Token:  token,
		ChatID: chatID,
	}
	sf.form = sf.createForm()
}

func (sf *settingsForm) GetForm() *huh.Form {
	return sf.form
}

func (sf *settingsForm) View() string {
	return sf.form.View()
}

// createSettingsTheme creates a custom theme for settings with accent colors
func createSettingsTheme() *huh.Theme {
	t := huh.ThemeCharm()

	// Customize colors with accent (cyan) for settings
	t.Focused.Title = lipgloss.NewStyle().
		Foreground(colorAccent).
		Bold(true)

	t.Focused.Description = lipgloss.NewStyle().
		Foreground(colorTextMuted).
		Italic(true)

	t.Focused.TextInput.Cursor = lipgloss.NewStyle().
		Foreground(colorAccent)

	t.Focused.TextInput.Placeholder = lipgloss.NewStyle().
		Foreground(colorTextSubtle).
		Italic(true)

	t.Focused.TextInput.Text = lipgloss.NewStyle().
		Foreground(colorText)

	t.Focused.Base = lipgloss.NewStyle().
		Padding(0, 1).
		BorderForeground(colorAccent)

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
		Foreground(colorAccentLight).
		Bold(true)

	t.Help.ShortDesc = lipgloss.NewStyle().
		Foreground(colorTextMuted)

	t.Help.ShortSeparator = lipgloss.NewStyle().
		Foreground(colorTextSubtle)

	return t
}
