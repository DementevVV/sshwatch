package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/DementevVV/sshwatch/internal/db"
)

// clamp restricts a value to be within a given range
func clamp(value, min, max int) int {
	if value < min {
		return min
	}
	if value > max {
		return max
	}
	return value
}

// maxInt returns the larger of two integers
func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// wrapText wraps text to fit within a specified width
func wrapText(text string, width int) string {
	if len(text) <= width {
		return text
	}

	var result strings.Builder
	words := strings.Fields(text)
	lineLen := 0

	for i, word := range words {
		wordLen := len(word)

		if lineLen+wordLen+1 > width && lineLen > 0 {
			result.WriteString("\n")
			lineLen = 0
		} else if i > 0 {
			result.WriteString(" ")
			lineLen++
		}

		result.WriteString(word)
		lineLen += wordLen
	}

	return result.String()
}

// View renders the current view based on state
func (m model) View() string {
	switch m.state {
	case stateWelcome:
		return m.welcomeView()
	case stateAddServer:
		return m.formView("Add Server", iconAdd)
	case stateEditServer:
		return m.formView("Edit Server", iconEdit)
	case stateServerMenu:
		return m.menuView()
	case stateSettings:
		return m.settingsView()
	case stateLogs:
		return m.logsView()
	default:
		return m.listView()
	}
}

func (m model) listView() string {
	// Adaptive sizing
	panelWidth := AdaptivePanelWidth(m.width)
	listHeight := AdaptiveListHeight(m.height)

	headerLines := 4
	listHeight = clamp(listHeight-headerLines, 5, listHeight)
	m.list.SetSize(panelWidth-4, listHeight)

	// Simple header
	serverCount := len(m.list.Items())
	logo := lipgloss.NewStyle().Foreground(colorPrimary).Bold(true).Render("🔐 SSHWatch")
	countBadge := lipgloss.NewStyle().Foreground(colorTextMuted).Render(fmt.Sprintf("(%d)", serverCount))
	headerLine := logo + " " + countBadge

	// Search bar
	searchLine := m.renderSearchBar(panelWidth - 4)

	// Main list panel
	listContent := m.renderListContent()
	listPanel := stylePanel.
		BorderForeground(colorBorder).
		Width(panelWidth).
		Render(lipgloss.JoinVertical(lipgloss.Left, searchLine, "", listContent))

	// Simple help bar
	size := GetScreenSize(m.width)
	helpItems := [][]string{
		{"a", "add"},
		{"enter", "open"},
		{"e", "edit"},
		{"d", "delete"},
		{"l", "logs"},
		{"s", "settings"},
		{"q", "quit"},
	}
	if size <= SizeSmall {
		helpItems = [][]string{
			{"a", "+"},
			{"↵", "open"},
			{"l", "logs"},
			{"s", "set"},
			{"q", "quit"},
		}
	}
	helpBar := RenderHelpBarAdaptive(helpItems, m.width)

	// Status message if any
	var statusLine string
	if m.deletePending {
		// Delete confirmation dialog
		dialogContent := lipgloss.JoinVertical(
			lipgloss.Left,
			lipgloss.NewStyle().Foreground(colorWarning).Bold(true).Render("Delete server?"),
			"",
			lipgloss.NewStyle().Foreground(colorText).Render(m.deleteName),
			"",
			lipgloss.JoinHorizontal(
				lipgloss.Left,
				styleHelpKey.Render("y")+" "+styleHelpText.Render("confirm"),
				"  ",
				styleHelpKey.Render("n")+" "+styleHelpText.Render("cancel"),
			),
		)
		confirmBox := styleDialogBox.
			BorderForeground(colorWarning).
			Render(dialogContent)

		if m.width > 0 && m.height > 0 {
			return renderModalOverlay(m.width, m.height, confirmBox)
		}
		return confirmBox
	}
	if m.statusMsg != "" {
		statusLine = "\n" + lipgloss.NewStyle().Foreground(colorTextDim).Render("→ "+m.statusMsg)
	}

	content := lipgloss.JoinVertical(
		lipgloss.Left,
		"",
		headerLine,
		"",
		listPanel,
		"",
		helpBar,
		statusLine,
	)

	if m.width > 0 && m.height > 0 {
		return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Top, content)
	}
	return content
}

func (m model) formView(title, icon string) string {
	formWidth := AdaptiveFormWidth(m.width)
	// Set form width to fit inside panel (account for padding/border)
	m.form.SetWidth(formWidth - 4)

	// Header
	header := lipgloss.NewStyle().Foreground(colorPrimary).Bold(true).Render(icon + " " + title)

	// Form
	formContent := m.form.View()

	// Status
	var statusLine string
	if m.statusMsg != "" {
		statusLine = "\n" + lipgloss.NewStyle().Foreground(colorError).Render("✕ "+m.statusMsg)
	}

	content := lipgloss.JoinVertical(
		lipgloss.Left,
		header,
		"",
		formContent,
		statusLine,
	)

	formPanel := stylePanelFocused.Width(formWidth).Render(content)

	if m.width > 0 && m.height > 0 {
		return Center(m.width, m.height, formPanel)
	}
	return formPanel
}

func (m model) settingsView() string {
	formWidth := AdaptiveFormWidth(m.width)
	// Set form width to fit inside panel (account for padding/border)
	m.settings.SetWidth(formWidth - 4)

	// Header
	header := lipgloss.NewStyle().Foreground(colorPrimary).Bold(true).Render("⚙ Telegram Settings")
	subtitle := lipgloss.NewStyle().Foreground(colorTextMuted).Render("Configure bot notifications")

	// Form
	formContent := m.settings.View()

	// Test hint
	testHint := lipgloss.NewStyle().Foreground(colorTextDim).Italic(true).Render("Press 't' to test")

	// Status
	var statusLine string
	if m.statusMsg != "" {
		if strings.Contains(m.statusMsg, "sent") || strings.Contains(m.statusMsg, "saved") {
			statusLine = "\n" + lipgloss.NewStyle().Foreground(colorSuccess).Render("✓ "+m.statusMsg)
		} else {
			statusLine = "\n" + lipgloss.NewStyle().Foreground(colorError).Render("✕ "+m.statusMsg)
		}
	}

	content := lipgloss.JoinVertical(
		lipgloss.Left,
		header,
		subtitle,
		"",
		formContent,
		"",
		testHint,
		statusLine,
	)

	formPanel := stylePanelAccent.Width(formWidth).Render(content)

	if m.width > 0 && m.height > 0 {
		return Center(m.width, m.height, formPanel)
	}
	return formPanel
}

func (m model) logsView() string {
	panelWidth := AdaptivePanelWidth(m.width)
	contentWidth := panelWidth - 6

	// Header with icon
	header := lipgloss.NewStyle().
		Foreground(colorPrimary).
		Bold(true).
		Render("📋 Activity Log")

	// Stats line
	totalLogs := len(m.logs)
	filteredCount := len(m.filteredLogs())
	statsText := fmt.Sprintf("%d entries", totalLogs)
	if m.logsFilter != "all" {
		statsText = fmt.Sprintf("%d of %d entries", filteredCount, totalLogs)
	}
	stats := lipgloss.NewStyle().Foreground(colorTextMuted).Render(statsText)

	// Filter chips
	filterBar := m.renderLogFilterChips()

	// Log entries
	logContent := m.renderLogsContent(contentWidth)

	// Pagination
	pageBar := m.renderLogsPagination()

	// Help bar
	helpItems := [][]string{
		{"f", "filter"},
		{"←→", "page"},
		{"r", "refresh"},
		{"esc", "back"},
	}
	helpBar := RenderHelpBarAdaptive(helpItems, m.width)

	content := lipgloss.JoinVertical(
		lipgloss.Left,
		header,
		stats,
		"",
		filterBar,
		"",
		logContent,
		"",
		pageBar,
		"",
		helpBar,
	)

	panel := stylePanelFocused.Width(panelWidth).Render(content)
	if m.width > 0 && m.height > 0 {
		return Center(m.width, m.height, panel)
	}
	return panel
}

func (m model) welcomeView() string {
	// Simple clean logo
	logo := lipgloss.NewStyle().Foreground(colorPrimary).Bold(true).Render("🔐 SSHWatch")
	version := lipgloss.NewStyle().Foreground(colorTextMuted).Render(appVersion)
	tagline := lipgloss.NewStyle().Foreground(colorTextDim).Italic(true).Render("Monitor SSH logins with Telegram alerts")

	// Simple feature list
	features := lipgloss.JoinVertical(lipgloss.Left,
		lipgloss.NewStyle().Foreground(colorTextDim).Render("• Manage multiple servers"),
		lipgloss.NewStyle().Foreground(colorTextDim).Render("• Deploy monitoring agents via SSH"),
		lipgloss.NewStyle().Foreground(colorTextDim).Render("• Get instant Telegram notifications"),
	)

	// Start hint
	startHint := lipgloss.JoinHorizontal(
		lipgloss.Center,
		styleHelpKey.Render("enter")+" "+styleHelpText.Render("start"),
		"  ",
		styleHelpKey.Render("q")+" "+styleHelpText.Render("quit"),
	)

	content := lipgloss.JoinVertical(
		lipgloss.Center,
		"",
		logo,
		version,
		"",
		tagline,
		"",
		features,
		"",
		startHint,
		"",
	)

	cardWidth := AdaptiveFormWidth(m.width)
	card := stylePanel.
		Width(cardWidth).
		BorderForeground(colorPrimary).
		Render(content)

	if m.width > 0 && m.height > 0 {
		return Center(m.width, m.height, card)
	}
	return card
}

func (m model) menuView() string {
	menuWidth := AdaptiveMenuWidth(m.width)

	srv, err := m.db.GetServerByID(m.menuServerID)
	if err != nil {
		errorContent := lipgloss.JoinVertical(
			lipgloss.Left,
			lipgloss.NewStyle().Foreground(colorError).Render("✕ "+err.Error()),
			"",
			RenderHelpBarAdaptive([][]string{{"esc", "back"}}, m.width),
		)
		errorBox := styleDialogBox.
			BorderForeground(colorError).
			Render(errorContent)

		if m.width > 0 && m.height > 0 {
			return Center(m.width, m.height, errorBox)
		}
		return errorBox
	}

	if m.hostKeyPrompt && m.hostKeyInfo != nil {
		hostLabel := m.hostKeyInfo.Hostname
		if hostLabel == "" {
			hostLabel = m.hostKeyInfo.RemoteAddr
		}
		fingerprint := m.hostKeyInfo.Fingerprint

		title := lipgloss.NewStyle().Foreground(colorWarning).Bold(true).Render("Trust host key?")
		body := lipgloss.JoinVertical(
			lipgloss.Left,
			lipgloss.NewStyle().Foreground(colorText).Render("Host: "+hostLabel),
			lipgloss.NewStyle().Foreground(colorTextMuted).Render("Fingerprint: "+fingerprint),
			"",
			lipgloss.NewStyle().Foreground(colorTextDim).Render("Verify this fingerprint out-of-band before trusting."),
		)
		if m.hostKeyNotice != "" {
			body = lipgloss.JoinVertical(
				lipgloss.Left,
				body,
				"",
				lipgloss.NewStyle().Foreground(colorAccent).Render(m.hostKeyNotice),
			)
		}

		help := RenderHelpBarAdaptive([][]string{
			{"t", "trust"},
			{"c", "copy"},
			{"n", "cancel"},
		}, m.width)

		content := lipgloss.JoinVertical(
			lipgloss.Left,
			title,
			"",
			body,
			"",
			help,
		)

		dialog := styleDialogBox.
			BorderForeground(colorWarning).
			Render(content)

		if m.width > 0 && m.height > 0 {
			return renderModalOverlay(m.width, m.height, dialog)
		}
		return dialog
	}

	// Server header
	serverName := lipgloss.NewStyle().Foreground(colorPrimary).Bold(true).Render(srv.Name)
	serverIP := lipgloss.NewStyle().Foreground(colorTextMuted).Render(srv.IPAddress + ":" + fmt.Sprint(srv.Port))
	statusBadge := RenderStatusBadge(srv.AgentEnabled, srv.AgentInstalled)
	header := lipgloss.JoinVertical(lipgloss.Left,
		serverName,
		lipgloss.JoinHorizontal(lipgloss.Left, serverIP, "  ", statusBadge),
	)

	// Recent activity
	logsTitle := lipgloss.NewStyle().Foreground(colorTextDim).Render("Recent:")
	cardWidth := menuWidth - 4
	logPreview := renderServerLogPreview(m.db, srv.ID, cardWidth)

	// Actions
	menuItems := []string{
		RenderMenuItemCompact("d", "Deploy"),
		RenderMenuItemCompact("r", "Remove"),
		RenderMenuItemCompact("e", "Enable"),
		RenderMenuItemCompact("x", "Disable"),
		RenderMenuItemCompact("s", "Status"),
		RenderMenuItemCompact("l", "Logs"),
	}
	menuContent := lipgloss.JoinVertical(lipgloss.Left, menuItems...)

	// Loading
	var loadingLine string
	if m.loading {
		label := "Working..."
		if m.loadingLabel != "" {
			label = m.loadingLabel
		}
		loadingLine = m.spin.View() + " " + lipgloss.NewStyle().Foreground(colorTextDim).Italic(true).Render(label)
	}

	// Status
	var statusOutput string
	if m.lastStatus != "" {
		wrapWidth := menuWidth - 8
		if wrapWidth < 25 {
			wrapWidth = 25
		}

		if strings.HasPrefix(m.lastStatus, "Recent Activity:") || strings.HasPrefix(m.lastStatus, "No logs") {
			statusOutput = lipgloss.NewStyle().Foreground(colorTextDim).Render(m.lastStatus)
		} else if strings.Contains(strings.ToLower(m.lastStatus), "error") ||
			strings.Contains(strings.ToLower(m.lastStatus), "failed") ||
			strings.Contains(strings.ToLower(m.lastStatus), "not found") ||
			strings.Contains(strings.ToLower(m.lastStatus), "ssh connection") {
			errText := wrapText(m.lastStatus, wrapWidth)
			statusOutput = lipgloss.NewStyle().Foreground(colorError).Render("✕ " + errText)
		} else if strings.Contains(m.lastStatus, "Active:") {
			statusOutput = lipgloss.NewStyle().Foreground(colorAccent).Bold(true).Render("◈ Status") + "\n" +
				lipgloss.NewStyle().Foreground(colorTextDim).Render(m.lastStatus)
		} else {
			statusOutput = lipgloss.NewStyle().Foreground(colorSuccess).Render("✓ " + m.lastStatus)
		}
	}

	// Help bar
	helpBar := RenderHelpBarAdaptive([][]string{{"esc", "back"}}, m.width)

	// Build content with cleaner structure
	var contentParts []string
	contentParts = append(contentParts, header, "")
	contentParts = append(contentParts, logsTitle, logPreview, "")
	contentParts = append(contentParts, menuContent)
	if loadingLine != "" {
		contentParts = append(contentParts, "", loadingLine)
	}
	if statusOutput != "" {
		contentParts = append(contentParts, "", statusOutput)
	}
	contentParts = append(contentParts, "", helpBar)

	content := lipgloss.JoinVertical(lipgloss.Left, contentParts...)

	menuPanel := stylePanelFocused.
		Width(menuWidth).
		Render(content)

	if m.width > 0 && m.height > 0 {
		return Center(m.width, m.height, menuPanel)
	}
	return menuPanel
}

// Helper view functions

func (m model) renderSearchBar(width int) string {
	if width < 28 {
		return ""
	}
	hint := styleHelpText.Render("/ to search")
	if m.searchActive {
		hint = styleHelpText.Render("esc to clear")
	}
	hintWidth := lipgloss.Width(hint)

	inputWidth := width - hintWidth - 6
	if inputWidth < 10 {
		inputWidth = width - 4
		hint = ""
		hintWidth = 0
	}
	m.searchInput.Width = inputWidth - 4

	prefix := lipgloss.NewStyle().Foreground(colorAccent).Render("🔎")
	boxStyle := lipgloss.NewStyle().
		Foreground(colorText).
		Background(colorSurface).
		Padding(0, 1).
		Border(lipgloss.NormalBorder()).
		BorderForeground(colorBorderDim)
	if m.searchActive {
		boxStyle = boxStyle.BorderForeground(colorPrimary)
	}
	searchBox := boxStyle.Render(lipgloss.JoinHorizontal(lipgloss.Left, prefix, " ", m.searchInput.View()))

	if hint == "" {
		return searchBox
	}
	gap := width - lipgloss.Width(searchBox) - hintWidth
	if gap < 1 {
		gap = 1
	}
	return lipgloss.JoinHorizontal(lipgloss.Center, searchBox, strings.Repeat(" ", gap), hint)
}

func (m model) renderListContent() string {
	if len(m.allItems) == 0 {
		return renderEmptyState(false)
	}
	if m.searchInput.Value() != "" && len(m.list.Items()) == 0 {
		return renderEmptyState(true)
	}
	return m.list.View()
}

func renderEmptyState(filtered bool) string {
	title := "No servers yet"
	body := "Press a to add your first server"
	if filtered {
		title = "No matches"
		body = "Try a different search or clear the filter"
	}
	header := lipgloss.NewStyle().Foreground(colorPrimary).Bold(true).Render(title)
	desc := lipgloss.NewStyle().Foreground(colorTextDim).Render(body)
	cta := lipgloss.NewStyle().Foreground(colorTextMuted).Render("Tip: / to search, a to add, s for settings")
	card := stylePanelSubtle.Render(lipgloss.JoinVertical(lipgloss.Center, "", "◆", header, "", desc, "", cta, ""))
	return card
}

func renderModalOverlay(width, height int, content string) string {
	if width <= 0 || height <= 0 {
		return content
	}
	overlay := lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, content)
	return lipgloss.NewStyle().
		Background(colorOverlay).
		Foreground(colorText).
		Width(width).
		Height(height).
		Render(overlay)
}

func renderServerStatusCard(srv *db.Server, width int) string {
	status := RenderServerStatus(srv.AgentEnabled, srv.AgentInstalled)
	return status
}

func renderServerLogPreview(database *db.DB, serverID int64, width int) string {
	logs, err := database.GetLogsByServerID(serverID, 3)
	if err != nil || len(logs) == 0 {
		return lipgloss.NewStyle().Foreground(colorTextMuted).Render("No recent activity")
	}
	var lines []string
	for _, l := range logs {
		ts := l.Timestamp.Format("01/02 15:04")
		msg := l.Message.String
		if msg == "" {
			msg = l.Action.String
		}
		icon := iconCheck
		color := colorSuccess
		if l.Status.String == "error" {
			icon = iconCross
			color = colorError
		}
		line := fmt.Sprintf("%s %s %s", icon, ts, Truncate(msg, width-20))
		lines = append(lines, lipgloss.NewStyle().Foreground(color).Render(line))
	}
	return strings.Join(lines, "\n")
}

func (m model) renderLogFilterChips() string {
	chip := func(label string, isActive bool) string {
		if isActive {
			return lipgloss.NewStyle().
				Foreground(colorBackground).
				Background(colorPrimary).
				Padding(0, 2).
				Bold(true).
				Render(label)
		}
		return lipgloss.NewStyle().
			Foreground(colorTextMuted).
			Background(colorSurface).
			Padding(0, 2).
			Render(label)
	}
	return lipgloss.JoinHorizontal(
		lipgloss.Left,
		chip("All", m.logsFilter == "all"),
		"  ",
		chip("✓ Success", m.logsFilter == "success"),
		"  ",
		chip("✕ Errors", m.logsFilter == "error"),
	)
}

func (m model) renderLogsContent(width int) string {
	logs := m.filteredLogs()
	if len(logs) == 0 {
		emptyMsg := "No activity recorded yet"
		if m.logsFilter != "all" {
			emptyMsg = "No " + m.logsFilter + " entries found"
		}
		return lipgloss.NewStyle().
			Foreground(colorTextMuted).
			Italic(true).
			Padding(2, 0).
			Render(emptyMsg)
	}

	start := m.logsPage * m.logsPageSize
	if start >= len(logs) {
		start = 0
	}
	end := start + m.logsPageSize
	if end > len(logs) {
		end = len(logs)
	}

	var lines []string
	for i, l := range logs[start:end] {
		ts := l.Timestamp.Format("Jan 02 15:04")
		action := l.Action.String
		msg := l.Message.String
		if msg == "" {
			msg = action
		}

		// Truncate message to fit
		maxMsgLen := width - 25
		if maxMsgLen > 0 && len(msg) > maxMsgLen {
			msg = msg[:maxMsgLen-1] + "…"
		}

		icon := iconCheck
		statusColor := colorSuccess
		if l.Status.String == "error" {
			icon = iconCross
			statusColor = colorError
		}

		// Alternating row background for readability
		rowStyle := lipgloss.NewStyle().Padding(0, 1)
		if i%2 == 0 {
			rowStyle = rowStyle.Background(colorSurface)
		}

		iconStyled := lipgloss.NewStyle().Foreground(statusColor).Render(icon)
		tsStyled := lipgloss.NewStyle().Foreground(colorTextDim).Render(ts)
		msgStyled := lipgloss.NewStyle().Foreground(colorText).Render(msg)

		row := rowStyle.Width(width).Render(
			fmt.Sprintf("%s  %s  %s", iconStyled, tsStyled, msgStyled),
		)
		lines = append(lines, row)
	}

	return strings.Join(lines, "\n")
}

func (m model) renderLogsPagination() string {
	logs := m.filteredLogs()
	if len(logs) == 0 {
		return ""
	}

	totalPages := maxInt(1, (len(logs)+m.logsPageSize-1)/m.logsPageSize)
	currentPage := m.logsPage + 1

	// Page indicator dots
	var dots []string
	for i := 1; i <= totalPages; i++ {
		if i == currentPage {
			dots = append(dots, lipgloss.NewStyle().Foreground(colorPrimary).Render("●"))
		} else {
			dots = append(dots, lipgloss.NewStyle().Foreground(colorTextSubtle).Render("○"))
		}
	}

	pageText := lipgloss.NewStyle().
		Foreground(colorTextMuted).
		Render(fmt.Sprintf("%d / %d", currentPage, totalPages))

	return lipgloss.JoinHorizontal(
		lipgloss.Center,
		strings.Join(dots, " "),
		"   ",
		pageText,
	)
}
