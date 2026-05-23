package styles

import "github.com/charmbracelet/lipgloss"

var (
	// Color palette
	Primary    = lipgloss.Color("#7C3AED")
	Secondary  = lipgloss.Color("#06B6D4")
	Success    = lipgloss.Color("#10B981")
	Warning    = lipgloss.Color("#F59E0B")
	Error      = lipgloss.Color("#EF4444")
	Background = lipgloss.Color("#1F2937")
	Foreground = lipgloss.Color("#F9FAFB")
	Muted      = lipgloss.Color("#9CA3AF")
	DarkBg     = lipgloss.Color("#111827")

	// Layout styles
	AppStyle = lipgloss.NewStyle().
			Background(Background)

	HeaderStyle = lipgloss.NewStyle().
			Background(Primary).
			Foreground(lipgloss.Color("#FFFFFF")).
			Padding(0, 2).
			Bold(true)

	MenuStyle = lipgloss.NewStyle().
			Padding(2, 4).
			Background(DarkBg)

	MenuItemStyle = lipgloss.NewStyle().
			Foreground(Foreground).
			Padding(0, 1)

	SelectedMenuItemStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#FFFFFF")).
				Background(Primary).
				Padding(0, 1).
				Bold(true)

	MenuItemNumberStyle = lipgloss.NewStyle().
				Foreground(Secondary).
				Bold(true).
				Width(4)

	MenuBorderStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(Primary).
			Padding(2, 4)

	FooterStyle = lipgloss.NewStyle().
			Background(lipgloss.Color("#374151")).
			Padding(1, 2)

	DevInfoStyle = lipgloss.NewStyle().
			Foreground(Muted).
			Italic(true)

	LinkStyle = lipgloss.NewStyle().
			Foreground(Secondary).
			Underline(true)
)
