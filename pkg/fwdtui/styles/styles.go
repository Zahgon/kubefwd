package styles

import "github.com/charmbracelet/lipgloss"

// color returns a lipgloss.Color, choosing light or dark variant based on the
// current theme set by SetDarkTheme.
func color(light, dark string) lipgloss.Color {
	_ = "STUB: not implemented"
	return *new(lipgloss.Color)
}

// isDark tracks the current theme. Default is dark (original behavior).
var isDark = true

// SetDarkTheme switches the color palette. Call this before the TUI starts.
// Passing false selects the light palette; true selects the dark palette.
func SetDarkTheme(dark bool) { _ = "STUB: not implemented"; return }

// IsDarkTheme returns the current theme setting.
func IsDarkTheme() bool { _ = "STUB: not implemented"; return false }

func applyTheme() {
	_ = "STUB: not implemented"
	// --- palette ---
	return
}

// --- header ---

// --- status ---

// --- log levels ---

// --- table ---

// --- status bar ---

// --- help modal ---

// --- section ---

// --- detail view ---

// --- sparkline ---

// --- HTTP log ---

// --- detail footer ---

// --- tabs ---

// --- browse modal ---

// All style variables — initialized with dark theme (default).
var (
	// Header styles
	HeaderTitleStyle   lipgloss.Style
	HeaderLinkStyle    lipgloss.Style
	HeaderVersionStyle lipgloss.Style

	// Status styles for port forwards
	StatusActiveStyle     lipgloss.Style
	StatusConnectingStyle lipgloss.Style
	StatusErrorStyle      lipgloss.Style
	StatusStoppingStyle   lipgloss.Style
	StatusPendingStyle    lipgloss.Style

	// Log level styles
	LogPanicStyle     lipgloss.Style
	LogFatalStyle     lipgloss.Style
	LogErrorStyle     lipgloss.Style
	LogWarnStyle      lipgloss.Style
	LogInfoStyle      lipgloss.Style
	LogDebugStyle     lipgloss.Style
	LogTraceStyle     lipgloss.Style
	LogTimestampStyle lipgloss.Style

	// Table styles
	TableHeaderStyle   lipgloss.Style
	TableSelectedStyle lipgloss.Style

	// Status bar styles
	StatusBarStyle      lipgloss.Style
	StatusBarErrorStyle lipgloss.Style
	StatusBarHelpStyle  lipgloss.Style

	// Help modal styles
	HelpModalStyle lipgloss.Style
	HelpTitleStyle lipgloss.Style
	HelpKeyStyle   lipgloss.Style
	HelpDescStyle  lipgloss.Style

	// Section styles
	SectionTitleStyle lipgloss.Style
	FocusAccentStyle  lipgloss.Style

	// Detail view styles
	DetailBorderStyle   lipgloss.Style
	DetailLabelStyle    lipgloss.Style
	DetailValueStyle    lipgloss.Style
	DetailHostnameStyle lipgloss.Style
	DetailSectionStyle  lipgloss.Style

	// Sparkline styles
	SparklineInStyle  lipgloss.Style
	SparklineOutStyle lipgloss.Style

	// HTTP log styles
	HTTPMethodGetStyle    lipgloss.Style
	HTTPMethodPostStyle   lipgloss.Style
	HTTPMethodPutStyle    lipgloss.Style
	HTTPMethodDeleteStyle lipgloss.Style
	HTTPMethodOtherStyle  lipgloss.Style
	HTTPStatus2xxStyle    lipgloss.Style
	HTTPStatus3xxStyle    lipgloss.Style
	HTTPStatus4xxStyle    lipgloss.Style
	HTTPStatus5xxStyle    lipgloss.Style
	HTTPPathStyle         lipgloss.Style
	HTTPTimestampStyle    lipgloss.Style
	HTTPDurationStyle     lipgloss.Style

	// Detail view footer/help styles
	DetailFooterStyle    lipgloss.Style
	DetailFooterKeyStyle lipgloss.Style

	// Tab styles
	TabActiveStyle   lipgloss.Style
	TabInactiveStyle lipgloss.Style

	// Browse modal styles
	BrowseModalStyle      lipgloss.Style
	BrowseTitleStyle      lipgloss.Style
	BrowseSubtitleStyle   lipgloss.Style
	BrowseHintStyle       lipgloss.Style
	BrowseItemStyle       lipgloss.Style
	BrowseSelectedStyle   lipgloss.Style
	BrowseForwardedStyle  lipgloss.Style
	BrowseForwardAllStyle lipgloss.Style
	HeaderContextStyle    lipgloss.Style
	HeaderHintStyle       lipgloss.Style
)

func init() {
	applyTheme()
}
