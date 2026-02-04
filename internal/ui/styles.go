package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// ============================================================================
// MODERN COLOR PALETTE
// Inspired by Claude Code, GitHub Copilot, Codex - soft gradients, muted tones
// ============================================================================

var (
	// Primary colors - soft purple/indigo gradient
	colorPrimary      = lipgloss.Color("#8B5CF6") // Vibrant violet
	colorPrimaryLight = lipgloss.Color("#A78BFA") // Light violet
	colorPrimaryDark  = lipgloss.Color("#7C3AED") // Deep violet
	colorPrimaryMuted = lipgloss.Color("#6D28D9") // Muted violet

	// Accent colors - cyan/teal for highlights
	colorAccent      = lipgloss.Color("#06B6D4") // Cyan
	colorAccentLight = lipgloss.Color("#22D3EE") // Light cyan
	colorAccentMuted = lipgloss.Color("#0891B2") // Muted cyan

	// Secondary accent - warm orange for special highlights
	colorSecondary      = lipgloss.Color("#F97316") // Orange
	colorSecondaryLight = lipgloss.Color("#FB923C") // Light orange

	// Status colors - modern, softer tones
	colorSuccess      = lipgloss.Color("#10B981") // Emerald
	colorSuccessLight = lipgloss.Color("#34D399") // Light emerald
	colorSuccessMuted = lipgloss.Color("#059669") // Muted emerald

	colorError      = lipgloss.Color("#EF4444") // Red
	colorErrorLight = lipgloss.Color("#F87171") // Light red
	colorErrorMuted = lipgloss.Color("#DC2626") // Muted red

	colorWarning      = lipgloss.Color("#F59E0B") // Amber
	colorWarningLight = lipgloss.Color("#FBBF24") // Light amber
	colorWarningMuted = lipgloss.Color("#D97706") // Muted amber

	// Neutral colors - refined grayscale
	colorText        = lipgloss.Color("#F9FAFB") // Near white
	colorTextSoft    = lipgloss.Color("#E5E7EB") // Soft white
	colorTextDim     = lipgloss.Color("#9CA3AF") // Dim text
	colorTextMuted   = lipgloss.Color("#6B7280") // Muted text
	colorTextSubtle  = lipgloss.Color("#4B5563") // Subtle text
	colorBorder      = lipgloss.Color("#374151") // Border
	colorBorderLight = lipgloss.Color("#4B5563") // Light border
	colorBorderDim   = lipgloss.Color("#1F2937") // Dim border
	colorBackground  = lipgloss.Color("#111827") // Background
	colorSurface     = lipgloss.Color("#1F2937") // Surface
	colorSurfaceHigh = lipgloss.Color("#374151") // Elevated surface
	colorOverlay     = lipgloss.Color("#0F172A") // Overlay
)

// Suppress unused variable warnings - these colors are available for future use
var (
	_ = colorPrimaryDark
	_ = colorPrimaryMuted
	_ = colorAccentMuted
	_ = colorSecondary
	_ = colorSecondaryLight
	_ = colorSuccessLight
	_ = colorErrorLight
	_ = colorWarningLight
	_ = colorWarningMuted
	_ = colorTextSoft
	_ = colorBorderLight
	_ = colorSurfaceHigh
	_ = colorOverlay
)

// ============================================================================
// MODERN ICONS & SYMBOLS
// Nerd Font compatible + Unicode fallbacks
// ============================================================================

const (
	// Navigation & UI
	iconArrowRight = "❯ "
	iconArrowLeft  = "❮ "
	iconArrowDown  = "▼ "
	iconArrowUp    = "▲ "
	iconChevron    = "› "
	iconDot        = "•"
	iconDotSmall   = "·"
	iconBullet     = "◦"
	iconPipe       = "│"
	iconCorner     = "╰"
	iconTee        = "├"
	iconHLine      = "─"
	iconVLine      = "│"
	iconCross      = "✕"
	iconPlus       = "+"

	// Status indicators
	iconCheck       = "✓"
	iconCheckCircle = "●"
	iconCrossCircle = "○"
	iconEnabled     = "◉ "
	iconDisabled    = "○ "
	iconWarning     = "⚠ "
	iconInfo        = "ℹ "
	iconQuestion    = "? "
	iconSparkle     = "✦ "

	// Objects
	iconServer    = "◆ "
	iconServerAlt = "▣ "
	iconKey       = "⚿ "
	iconLock      = "🔒 "
	iconUnlock    = "🔓 "
	iconGear      = "⚙ "
	iconTelegram  = "✈ "
	iconCloud     = "☁ "

	// Actions
	iconAdd      = "+ "
	iconDelete   = "✕ "
	iconEdit     = "✎ "
	iconDeploy   = "↗ "
	iconDownload = "↓ "
	iconUpload   = "↑ "
	iconRefresh  = "↻ "
	iconStatus   = "◈ "
	iconLogs     = "☰ "
	iconSettings = "⚙ "

	// Spinners (for animation)
	spinnerFrames = "⠋⠙⠹⠸⠼⠴⠦⠧⠇⠏"
)

// Suppress unused constant warnings
var (
	_ = iconArrowLeft
	_ = iconArrowDown
	_ = iconArrowUp
	_ = iconChevron
	_ = iconDotSmall
	_ = iconBullet
	_ = iconPipe
	_ = iconCorner
	_ = iconTee
	_ = iconVLine
	_ = iconPlus
	_ = iconCheckCircle
	_ = iconCrossCircle
	_ = iconQuestion
	_ = iconSparkle
	_ = iconServer
	_ = iconKey
	_ = iconUnlock
	_ = iconGear
	_ = iconTelegram
	_ = iconCloud
	_ = iconDownload
	_ = iconUpload
	_ = iconRefresh
	_ = iconLogs
	_ = spinnerFrames
)

// ============================================================================
// BRANDING & LOGO
// Modern, minimal aesthetic
// ============================================================================

const (
	// Compact logo for any screen
	logoCompact = "SSH Monitor"

	// Small logo with icon
	logoSmall = "🔐 SSH"

	// Minimal logo
	logoMinimal = "🔐 SSHWatch"

	// Modern ASCII art logo - simple and elegant
	logoModern = `
   ╭──────────────────────────────────╮
   │  🔐  SSHWatch Monitor            │
   ╰──────────────────────────────────╯`

	// Stylish minimal logo
	logoStylish = `┌─────────────────────────────────────┐
│         🔐 SSHWatch                 │
│              Monitor                │
└─────────────────────────────────────┘`

	// Ultra minimal for small screens
	logoMicro = "🔐"
)

// Suppress unused constant warnings
var (
	_ = logoCompact
	_ = logoModern
	_ = logoStylish
)

// ============================================================================
// RESPONSIVE BREAKPOINTS
// ============================================================================

const (
	breakpointXS = 40  // Extra small (< 40 cols)
	breakpointSM = 60  // Small (40-60 cols)
	breakpointMD = 80  // Medium (60-80 cols)
	breakpointLG = 100 // Large (80-100 cols)
	// XL = > 100 cols
)

// ScreenSize category
type ScreenSize int

const (
	SizeXS ScreenSize = iota
	SizeSmall
	SizeMedium
	SizeLarge
	SizeXL
)

// GetScreenSize returns screen size category
func GetScreenSize(width int) ScreenSize {
	switch {
	case width < breakpointXS:
		return SizeXS
	case width < breakpointSM:
		return SizeSmall
	case width < breakpointMD:
		return SizeMedium
	case width < breakpointLG:
		return SizeLarge
	default:
		return SizeXL
	}
}

// ============================================================================
// BASE STYLES - Typography & Spacing
// ============================================================================

var (
	// Text styles
	styleTextPrimary = lipgloss.NewStyle().
				Foreground(colorText)

	styleTextSecondary = lipgloss.NewStyle().
				Foreground(colorTextDim)

	styleTextMuted = lipgloss.NewStyle().
			Foreground(colorTextMuted)

	styleTextSubtle = lipgloss.NewStyle().
			Foreground(colorTextSubtle)

	// Emphasis styles
	styleBold = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorText)

	styleItalic = lipgloss.NewStyle().
			Italic(true).
			Foreground(colorTextDim)

	styleCode = lipgloss.NewStyle().
			Foreground(colorAccentLight).
			Background(colorSurface).
			Padding(0, 1)
)

// Suppress unused variable warnings
var (
	_ = styleTextPrimary
	_ = styleTextSecondary
	_ = styleTextMuted
	_ = styleTextSubtle
	_ = styleBold
	_ = styleItalic
	_ = styleCode
)

// ============================================================================
// BRANDING STYLES
// ============================================================================

var (
	styleLogo = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorPrimary)

	styleLogoAccent = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorAccent)

	styleLogoGradient = lipgloss.NewStyle().
				Bold(true).
				Foreground(colorPrimaryLight)

	styleVersion = lipgloss.NewStyle().
			Foreground(colorTextMuted).
			Italic(true)

	styleBrandTag = lipgloss.NewStyle().
			Foreground(colorTextSubtle).
			Background(colorSurface).
			Padding(0, 1).
			Italic(true)
)

// Suppress unused variable warnings
var (
	_ = styleLogoAccent
	_ = styleLogoGradient
	_ = styleBrandTag
)

// ============================================================================
// TITLE & HEADING STYLES
// ============================================================================

var (
	styleTitle = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorPrimary).
			MarginBottom(1)

	styleTitleLarge = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorPrimary).
			PaddingBottom(1)

	styleTitleAccent = lipgloss.NewStyle().
				Bold(true).
				Foreground(colorAccent)

	styleSubtitle = lipgloss.NewStyle().
			Foreground(colorTextDim).
			MarginBottom(1)

	styleTagline = lipgloss.NewStyle().
			Foreground(colorTextDim).
			Italic(true)

	styleSectionTitle = lipgloss.NewStyle().
				Foreground(colorPrimaryLight).
				Bold(true).
				MarginTop(1).
				MarginBottom(1)
)

// Suppress unused variable warnings
var (
	_ = styleTitle
	_ = styleTitleAccent
	_ = styleSubtitle
	_ = styleTagline
	_ = styleSectionTitle
)

// ============================================================================
// PANEL & CONTAINER STYLES
// Modern card-like design with subtle borders
// ============================================================================

var (
	// Standard panel with rounded borders
	stylePanel = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colorBorder).
			Padding(1, 2)

	// Focused panel with primary highlight
	stylePanelFocused = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(colorPrimary).
				Padding(1, 2)

	// Accent panel for special content
	stylePanelAccent = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(colorAccent).
				Padding(1, 2)

	// Subtle panel with dim border
	stylePanelSubtle = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(colorBorderDim).
				Padding(1, 2)

	// Card style - elevated container
	styleCard = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colorPrimaryLight).
			Padding(2, 3)

	// Glass-like panel effect
	styleGlassPanel = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colorBorderLight).
			Padding(1, 2)

	// Header bar style
	styleHeader = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorText).
			Background(colorPrimary).
			Padding(0, 2).
			MarginBottom(1)

	// Inline container
	styleInlineContainer = lipgloss.NewStyle().
				Padding(0, 1)
)

// Suppress unused variable warnings
var (
	_ = stylePanelSubtle
	_ = styleGlassPanel
	_ = styleHeader
	_ = styleInlineContainer
)

// ============================================================================
// STATUS INDICATOR STYLES
// Clear, accessible status communication
// ============================================================================

var (
	styleStatusEnabled = lipgloss.NewStyle().
				Foreground(colorSuccess).
				Bold(true)

	styleStatusDisabled = lipgloss.NewStyle().
				Foreground(colorTextMuted)

	styleStatusPending = lipgloss.NewStyle().
				Foreground(colorWarning).
				Bold(true)

	styleStatusInfo = lipgloss.NewStyle().
			Foreground(colorAccent).
			Bold(true)

	styleStatusError = lipgloss.NewStyle().
				Foreground(colorError).
				Bold(true)
)

// Suppress unused variable warnings
var (
	_ = styleStatusInfo
	_ = styleStatusError
)

// ============================================================================
// BADGE STYLES
// Compact status indicators
// ============================================================================

var (
	styleBadgeSuccess = lipgloss.NewStyle().
				Foreground(colorSuccess).
				Bold(true)

	styleBadgeError = lipgloss.NewStyle().
			Foreground(colorError).
			Bold(true)

	styleBadgeWarning = lipgloss.NewStyle().
				Foreground(colorWarning).
				Bold(true)

	styleBadgeInfo = lipgloss.NewStyle().
			Foreground(colorAccent).
			Bold(true)

	styleBadgePrimary = lipgloss.NewStyle().
				Foreground(colorPrimary).
				Bold(true)

	// Pill badges with background
	stylePillSuccess = lipgloss.NewStyle().
				Foreground(colorText).
				Background(colorSuccessMuted).
				Padding(0, 1).
				Bold(true)

	stylePillError = lipgloss.NewStyle().
			Foreground(colorText).
			Background(colorErrorMuted).
			Padding(0, 1).
			Bold(true)

	stylePillWarning = lipgloss.NewStyle().
				Foreground(colorBackground).
				Background(colorWarning).
				Padding(0, 1).
				Bold(true)

	stylePillInfo = lipgloss.NewStyle().
			Foreground(colorText).
			Background(colorAccentMuted).
			Padding(0, 1).
			Bold(true)

	stylePillMuted = lipgloss.NewStyle().
			Foreground(colorTextDim).
			Background(colorSurface).
			Padding(0, 1)
)

// Suppress unused variable warnings
var (
	_ = styleBadgeSuccess
	_ = styleBadgeError
	_ = styleBadgeWarning
	_ = styleBadgeInfo
	_ = styleBadgePrimary
	_ = stylePillError
	_ = stylePillInfo
)

// ============================================================================
// FORM STYLES
// Clean, modern input styling
// ============================================================================

var (
	styleFormTitle = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorPrimary).
			MarginBottom(1)

	styleFormLabel = lipgloss.NewStyle().
			Foreground(colorTextDim).
			Width(12)

	styleFormLabelFocused = lipgloss.NewStyle().
				Foreground(colorPrimary).
				Bold(true).
				Width(12)

	styleFormInput = lipgloss.NewStyle().
			Foreground(colorText)

	styleFormInputFocused = lipgloss.NewStyle().
				Foreground(colorPrimary)

	styleFormInputPlaceholder = lipgloss.NewStyle().
					Foreground(colorTextSubtle).
					Italic(true)

	styleFormError = lipgloss.NewStyle().
			Foreground(colorError).
			Italic(true).
			PaddingLeft(2)

	styleFormHint = lipgloss.NewStyle().
			Foreground(colorTextMuted).
			Italic(true).
			MarginTop(1)

	styleFormDivider = lipgloss.NewStyle().
				Foreground(colorBorderDim).
				MarginTop(1).
				MarginBottom(1)
)

// Suppress unused variable warnings
var (
	_ = styleFormTitle
	_ = styleFormInputPlaceholder
	_ = styleFormError
	_ = styleFormHint
	_ = styleFormDivider
)

// ============================================================================
// LIST STYLES
// Elegant list rendering
// ============================================================================

var (
	styleListTitle = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorPrimary).
			Padding(0, 1).
			MarginBottom(1)

	styleListItem = lipgloss.NewStyle().
			Foreground(colorText).
			PaddingLeft(2)

	styleListItemSelected = lipgloss.NewStyle().
				Foreground(colorPrimary).
				Bold(true).
				PaddingLeft(1)

	styleListItemDim = lipgloss.NewStyle().
				Foreground(colorTextMuted).
				PaddingLeft(2)

	styleListDescription = lipgloss.NewStyle().
				Foreground(colorTextDim).
				PaddingLeft(4)

	styleListCounter = lipgloss.NewStyle().
				Foreground(colorTextMuted).
				Italic(true)
)

// Suppress unused variable warnings
var (
	_ = styleListTitle
	_ = styleListItem
	_ = styleListItemSelected
	_ = styleListItemDim
	_ = styleListDescription
	_ = styleListCounter
)

// ============================================================================
// MENU STYLES
// Modern menu components
// ============================================================================

var (
	styleMenuTitle = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorPrimary).
			MarginBottom(1)

	styleMenuItem = lipgloss.NewStyle().
			Foreground(colorText).
			PaddingLeft(2)

	styleMenuItemHighlight = lipgloss.NewStyle().
				Foreground(colorAccent).
				Bold(true)

	styleMenuItemSelected = lipgloss.NewStyle().
				Foreground(colorPrimary).
				Bold(true).
				PaddingLeft(1)

	styleMenuKey = lipgloss.NewStyle().
			Foreground(colorPrimaryLight).
			Bold(true)

	styleMenuKeyBracket = lipgloss.NewStyle().
				Foreground(colorTextSubtle)

	styleMenuDivider = lipgloss.NewStyle().
				Foreground(colorBorderDim).
				MarginTop(1).
				MarginBottom(1)

	styleMenuHint = lipgloss.NewStyle().
			Foreground(colorTextMuted).
			Italic(true).
			PaddingLeft(2)
)

// Suppress unused variable warnings
var (
	_ = styleMenuTitle
	_ = styleMenuItemHighlight
	_ = styleMenuItemSelected
	_ = styleMenuHint
)

// ============================================================================
// HELP & FOOTER STYLES
// Subtle, non-intrusive help text
// ============================================================================

var (
	styleHelp = lipgloss.NewStyle().
			Foreground(colorTextMuted).
			MarginTop(1)

	styleHelpKey = lipgloss.NewStyle().
			Foreground(colorPrimaryLight).
			Bold(true)

	styleHelpText = lipgloss.NewStyle().
			Foreground(colorTextMuted)

	styleHelpDivider = lipgloss.NewStyle().
				Foreground(colorTextSubtle).
				SetString(" · ")

	styleFooter = lipgloss.NewStyle().
			Foreground(colorTextMuted).
			MarginTop(1).
			BorderTop(true).
			BorderStyle(lipgloss.NormalBorder()).
			BorderForeground(colorBorderDim).
			PaddingTop(1)

	styleFooterCompact = lipgloss.NewStyle().
				Foreground(colorTextSubtle).
				MarginTop(1)
)

// Suppress unused variable warnings
var (
	_ = styleHelp
	_ = styleFooter
	_ = styleFooterCompact
)

// ============================================================================
// MESSAGE STYLES
// Clear feedback communication
// ============================================================================

var (
	styleSuccess = lipgloss.NewStyle().
			Foreground(colorSuccess).
			Bold(true)

	styleError = lipgloss.NewStyle().
			Foreground(colorError).
			Bold(true)

	styleWarning = lipgloss.NewStyle().
			Foreground(colorWarning).
			Bold(true)

	styleInfo = lipgloss.NewStyle().
			Foreground(colorAccent).
			Bold(true)
)

// Suppress unused variable warnings
var (
	_ = styleSuccess
	_ = styleError
	_ = styleWarning
	_ = styleInfo
)

// ============================================================================
// SPINNER & PROGRESS STYLES
// ============================================================================

var (
	styleSpinner = lipgloss.NewStyle().
			Foreground(colorPrimary)

	styleSpinnerText = lipgloss.NewStyle().
				Foreground(colorTextDim).
				Italic(true)

	styleProgressFilled = lipgloss.NewStyle().
				Foreground(colorPrimary)

	styleProgressEmpty = lipgloss.NewStyle().
				Foreground(colorBorderDim)

	styleProgressLabel = lipgloss.NewStyle().
				Foreground(colorTextDim)
)

// Suppress unused variable warnings
var (
	_ = styleSpinnerText
	_ = styleProgressFilled
	_ = styleProgressEmpty
	_ = styleProgressLabel
)

// ============================================================================
// DIALOG STYLES
// Modal-like overlays
// ============================================================================

var (
	styleDialogBox = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colorBorderLight).
			Padding(1, 2).
			Background(colorSurface)

	styleDialogTitle = lipgloss.NewStyle().
				Bold(true).
				Foreground(colorPrimary).
				MarginBottom(1)

	styleDialogTitleWarning = lipgloss.NewStyle().
				Bold(true).
				Foreground(colorWarning).
				MarginBottom(1)

	styleDialogText = lipgloss.NewStyle().
			Foreground(colorText)

	styleDialogButton = lipgloss.NewStyle().
				Foreground(colorTextDim).
				MarginTop(1)

	styleDialogButtonHighlight = lipgloss.NewStyle().
					Foreground(colorPrimary).
					Bold(true)

	styleDialogDanger = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(colorError).
				Padding(1, 2).
				Background(colorSurface)
)

// Suppress unused variable warnings
var (
	_ = styleDialogTitle
	_ = styleDialogTitleWarning
	_ = styleDialogText
	_ = styleDialogButton
	_ = styleDialogButtonHighlight
	_ = styleDialogDanger
)

// ============================================================================
// RESPONSIVE HELPER FUNCTIONS
// ============================================================================

// AdaptiveWidth calculates responsive width
func AdaptiveWidth(screenWidth, minWidth, preferredWidth, maxWidth int) int {
	available := screenWidth - 4
	if available < minWidth {
		return minWidth
	}
	if available > maxWidth {
		return maxWidth
	}
	if available > preferredWidth {
		return preferredWidth
	}
	return available
}

// AdaptivePanelWidth for main panels
func AdaptivePanelWidth(screenWidth int) int {
	size := GetScreenSize(screenWidth)
	switch size {
	case SizeXS:
		return AdaptiveWidth(screenWidth, 35, 38, 40)
	case SizeSmall:
		return AdaptiveWidth(screenWidth, 40, 50, 58)
	case SizeMedium:
		return AdaptiveWidth(screenWidth, 50, 65, 76)
	case SizeLarge:
		return AdaptiveWidth(screenWidth, 60, 75, 90)
	default:
		return AdaptiveWidth(screenWidth, 70, 85, 100)
	}
}

// AdaptiveFormWidth for forms
func AdaptiveFormWidth(screenWidth int) int {
	size := GetScreenSize(screenWidth)
	switch size {
	case SizeXS:
		return AdaptiveWidth(screenWidth, 32, 36, 40)
	case SizeSmall:
		return AdaptiveWidth(screenWidth, 38, 48, 55)
	case SizeMedium:
		return AdaptiveWidth(screenWidth, 45, 58, 68)
	default:
		return AdaptiveWidth(screenWidth, 50, 65, 75)
	}
}

// AdaptiveMenuWidth for menus
func AdaptiveMenuWidth(screenWidth int) int {
	size := GetScreenSize(screenWidth)
	switch size {
	case SizeXS:
		return AdaptiveWidth(screenWidth, 30, 35, 40)
	case SizeSmall:
		return AdaptiveWidth(screenWidth, 35, 45, 55)
	case SizeMedium:
		return AdaptiveWidth(screenWidth, 45, 55, 65)
	default:
		return AdaptiveWidth(screenWidth, 50, 60, 70)
	}
}

// AdaptiveListHeight calculates list height
func AdaptiveListHeight(screenHeight int) int {
	reserved := 10
	available := screenHeight - reserved
	if available < 5 {
		return 5
	}
	if available > 30 {
		return 30
	}
	return available
}

// ============================================================================
// RENDER HELPER FUNCTIONS
// ============================================================================

// RenderStatusBadge renders a status badge
func RenderStatusBadge(enabled, installed bool) string {
	if !installed {
		return stylePillWarning.Render(" pending ")
	}
	if enabled {
		return stylePillSuccess.Render(" active ")
	}
	return stylePillMuted.Render(" inactive ")
}

// RenderServerStatus renders server status indicator
func RenderServerStatus(enabled, installed bool) string {
	if !installed {
		return styleStatusPending.Render(iconWarning + "not installed")
	}
	if enabled {
		return styleStatusEnabled.Render(iconEnabled + "active")
	}
	return styleStatusDisabled.Render(iconDisabled + "inactive")
}

// RenderHelpBar renders a help bar
func RenderHelpBar(items [][]string) string {
	var parts []string
	for _, item := range items {
		key := styleHelpKey.Render(item[0])
		text := styleHelpText.Render(item[1])
		parts = append(parts, key+" "+text)
	}
	return strings.Join(parts, styleHelpDivider.String())
}

// RenderHelpBarAdaptive renders help bar adapted to screen width
func RenderHelpBarAdaptive(items [][]string, width int) string {
	size := GetScreenSize(width)

	var parts []string
	for _, item := range items {
		key := item[0]
		label := item[1]

		// Truncate labels on small screens
		if size <= SizeSmall && len(label) > 5 {
			label = label[:4]
		}

		keyStyle := styleHelpKey.Render(key)
		labelStyle := styleHelpText.Render(label)
		parts = append(parts, keyStyle+" "+labelStyle)
	}

	if size <= SizeSmall {
		return strings.Join(parts, " ")
	}
	return strings.Join(parts, styleHelpDivider.String())
}

// RenderMenuItem renders a menu item
func RenderMenuItem(key, label string) string {
	bracket := styleMenuKeyBracket
	return bracket.Render("[") + styleMenuKey.Render(key) + bracket.Render("]") + " " + styleMenuItem.Render(label)
}

// RenderMenuItemCompact renders compact menu item
func RenderMenuItemCompact(key, label string) string {
	return styleMenuKey.Render(key) + " " + styleMenuItem.Render(label)
}

// RenderDivider renders a horizontal divider
func RenderDivider(width int) string {
	if width < 10 {
		width = 10
	}
	return styleMenuDivider.Render(strings.Repeat(iconHLine, width))
}

// RenderGradientDivider renders a faded divider
func RenderGradientDivider(width int) string {
	if width < 10 {
		width = 10
	}
	mid := width / 2
	left := strings.Repeat(iconHLine, mid)
	right := strings.Repeat(iconHLine, width-mid)
	return lipgloss.NewStyle().Foreground(colorBorderDim).Render(left) +
		lipgloss.NewStyle().Foreground(colorBorder).Render(right)
}

// Center places content in center
func Center(width, height int, content string) string {
	return lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, content)
}

// CenterHorizontal centers content horizontally
func CenterHorizontal(width int, content string) string {
	return lipgloss.PlaceHorizontal(width, lipgloss.Center, content)
}

// ============================================================================
// ADAPTIVE LOGO FUNCTION
// ============================================================================

// GetAdaptiveLogo returns logo based on screen size
func GetAdaptiveLogo(width int) string {
	size := GetScreenSize(width)
	switch size {
	case SizeXS:
		return logoMicro
	case SizeSmall:
		return logoSmall
	default:
		return logoMinimal
	}
}

// ============================================================================
// BOX DRAWING UTILITIES
// ============================================================================

// BoxStyle defines box border style
type BoxStyle int

const (
	BoxRounded BoxStyle = iota
	BoxDouble
	BoxSimple
	BoxHeavy
)

// DrawBox draws a box around content
func DrawBox(content string, width int, style BoxStyle) string {
	var borderStyle lipgloss.Border
	switch style {
	case BoxDouble:
		borderStyle = lipgloss.DoubleBorder()
	case BoxSimple:
		borderStyle = lipgloss.NormalBorder()
	case BoxHeavy:
		borderStyle = lipgloss.ThickBorder()
	default:
		borderStyle = lipgloss.RoundedBorder()
	}

	return lipgloss.NewStyle().
		Border(borderStyle).
		BorderForeground(colorBorder).
		Width(width).
		Padding(1, 2).
		Render(content)
}

// ============================================================================
// SPACING UTILITIES
// ============================================================================

// Spacer returns vertical space
func Spacer(lines int) string {
	return strings.Repeat("\n", lines)
}

// Padding returns horizontal padding
func Padding(chars int) string {
	return strings.Repeat(" ", chars)
}

// ============================================================================
// TEXT UTILITIES
// ============================================================================

// Truncate truncates string with ellipsis
func Truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	if maxLen < 4 {
		return s[:maxLen]
	}
	return s[:maxLen-3] + "..."
}

// WrapText wraps text to fit width
func WrapText(text string, width int) string {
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
