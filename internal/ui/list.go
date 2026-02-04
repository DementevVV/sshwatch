package ui

import (
	"fmt"
	"io"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type ServerItem struct {
	ID        int64
	Name      string
	IP        string
	Port      int
	Enabled   bool
	Installed bool
}

func (i ServerItem) Title() string { return i.Name }

func (i ServerItem) Description() string {
	return fmt.Sprintf("%s:%d", i.IP, i.Port)
}

func (i ServerItem) FilterValue() string { return i.Name }

// Modern server list delegate with clean, minimal design
type serverDelegate struct {
	styles serverDelegateStyles
}

type serverDelegateStyles struct {
	normalTitle    lipgloss.Style
	normalDesc     lipgloss.Style
	selectedTitle  lipgloss.Style
	selectedDesc   lipgloss.Style
	statusEnabled  lipgloss.Style
	statusDisabled lipgloss.Style
	statusPending  lipgloss.Style
	dimmedTitle    lipgloss.Style
	dimmedDesc     lipgloss.Style
	indexStyle     lipgloss.Style
}

func newServerDelegate() serverDelegate {
	return serverDelegate{
		styles: serverDelegateStyles{
			normalTitle: lipgloss.NewStyle().
				Foreground(colorText).
				Padding(0, 0, 0, 2),
			normalDesc: lipgloss.NewStyle().
				Foreground(colorTextDim).
				Padding(0, 0, 0, 4),
			selectedTitle: lipgloss.NewStyle().
				Foreground(colorPrimary).
				Bold(true).
				Padding(0, 0, 0, 2),
			selectedDesc: lipgloss.NewStyle().
				Foreground(colorTextDim).
				Padding(0, 0, 0, 4),
			statusEnabled: lipgloss.NewStyle().
				Foreground(colorSuccess),
			statusDisabled: lipgloss.NewStyle().
				Foreground(colorTextMuted),
			statusPending: lipgloss.NewStyle().
				Foreground(colorWarning),
			dimmedTitle: lipgloss.NewStyle().
				Foreground(colorTextMuted).
				Padding(0, 0, 0, 2),
			dimmedDesc: lipgloss.NewStyle().
				Foreground(colorBorderDim).
				Padding(0, 0, 0, 4),
			indexStyle: lipgloss.NewStyle().
				Foreground(colorTextSubtle).
				Width(3),
		},
	}
}

func (d serverDelegate) Height() int                             { return 2 }
func (d serverDelegate) Spacing() int                            { return 1 }
func (d serverDelegate) Update(_ tea.Msg, _ *list.Model) tea.Cmd { return nil }

func (d serverDelegate) Render(w io.Writer, m list.Model, index int, listItem list.Item) {
	item, ok := listItem.(ServerItem)
	if !ok {
		return
	}

	isSelected := index == m.Index()
	isCurrent := m.FilterState() == list.Filtering

	// Build status indicator with modern badges
	var statusBadge string
	if !item.Installed {
		statusBadge = d.styles.statusPending.Render("○ pending")
	} else if item.Enabled {
		statusBadge = d.styles.statusEnabled.Render("● active")
	} else {
		statusBadge = d.styles.statusDisabled.Render("○ inactive")
	}

	// Format server lines with clean minimal design
	var titleLine, descLine string

	if isSelected && !isCurrent {
		// Selected item - highlighted with accent, arrow replaces spaces
		titleLine = d.styles.selectedTitle.Render("→ " + item.Name)

		// Pad IP:Port to fixed width (20 chars) for alignment
		ipPort := fmt.Sprintf("%-20s", fmt.Sprintf("%s:%d", item.IP, item.Port))
		ipPortStyled := lipgloss.NewStyle().Foreground(colorTextMuted).Render(ipPort)
		descLine = d.styles.selectedDesc.Render(ipPortStyled + " " + statusBadge)
	} else if isCurrent {
		// Filtering mode - dimmed
		titleLine = d.styles.dimmedTitle.Render("  " + item.Name)

		// Pad IP:Port to fixed width (20 chars) for alignment
		ipPort := fmt.Sprintf("%-20s", fmt.Sprintf("%s:%d", item.IP, item.Port))
		descLine = d.styles.dimmedDesc.Render(ipPort + " " + statusBadge)
	} else {
		// Normal item - subtle styling
		titleLine = d.styles.normalTitle.Render("  " + item.Name)

		// Pad IP:Port to fixed width (20 chars) for alignment
		ipPort := fmt.Sprintf("%-20s", fmt.Sprintf("%s:%d", item.IP, item.Port))
		ipPortStyled := lipgloss.NewStyle().Foreground(colorTextSubtle).Render(ipPort)
		descLine = d.styles.normalDesc.Render(ipPortStyled + " " + statusBadge)
	}

	_, _ = fmt.Fprintf(w, "%s\n%s", titleLine, descLine)
}

func NewServerList(items []ServerItem, width, height int) list.Model {
	listItems := make([]list.Item, 0, len(items))
	for _, it := range items {
		listItems = append(listItems, it)
	}

	delegate := newServerDelegate()
	l := list.New(listItems, delegate, width, height)

	// Modern minimal title
	l.Title = ""
	l.Styles.Title = lipgloss.NewStyle().
		Foreground(colorPrimary).
		Bold(true).
		MarginBottom(1)

	// Empty state with modern styling
	l.Styles.NoItems = lipgloss.NewStyle().
		Foreground(colorTextMuted).
		Padding(2, 2).
		SetString("  No servers yet · press a to add")

	// Filter styles - modern look
	l.Styles.FilterPrompt = lipgloss.NewStyle().
		Foreground(colorAccent).
		Bold(true)
	l.Styles.FilterCursor = lipgloss.NewStyle().
		Foreground(colorPrimary)

	// Pagination - minimal dots
	l.Styles.PaginationStyle = lipgloss.NewStyle().
		Foreground(colorTextMuted).
		Padding(1, 0, 0, 2)

	// Active pagination dot
	l.Styles.ActivePaginationDot = lipgloss.NewStyle().
		Foreground(colorPrimary).
		SetString("●")

	// Inactive pagination dot
	l.Styles.InactivePaginationDot = lipgloss.NewStyle().
		Foreground(colorBorderDim).
		SetString("○")

	// Help styles - subtle
	l.Styles.HelpStyle = lipgloss.NewStyle().
		Foreground(colorTextSubtle).
		Padding(1, 0, 0, 2)

	l.SetShowStatusBar(false)
	l.SetFilteringEnabled(true)
	l.SetShowHelp(false)
	l.SetShowTitle(false)
	l.SetShowPagination(true)
	l.DisableQuitKeybindings()

	// Custom status bar format
	l.StatusMessageLifetime = 3

	return l
}
