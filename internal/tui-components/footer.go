package tuicomponents

import (
	"github.com/charmbracelet/lipgloss"
)

type Footer struct {
	width int
}

func NewFooter() *Footer {
	return &Footer{}
}

func (f *Footer) SetWidth(width int) {
	f.width = width
}

func (f *Footer) View() string {
	// Style definitions
	separator := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#30363D")).
		Render("•")

	linkStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#58A6FF")).
		Bold(true)

	textStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#8B949E"))

	highlightStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#F9FAFB")).
		Bold(true)

	// Build the footer content as a single line
	elements := []string{
		highlightStyle.Render("Yutyrannus"),
		textStyle.Render("by"),
		highlightStyle.Render("Xia"),
		separator,
		textStyle.Render("🐙"),
		linkStyle.Render("github.com/a4arpon"),
		separator,
		textStyle.Render("💼"),
		linkStyle.Render("linkedin.com/in/a4arpon"),
		separator,
		textStyle.Italic(true).Render("✨ Available for project & contract work"),
	}

	// Join with spaces
	var footerContent string
	for i, elem := range elements {
		if i > 0 {
			footerContent += " "
		}
		footerContent += elem
	}

	// Center the content
	centeredContent := lipgloss.NewStyle().
		Width(f.width - 4). // Account for padding
		Align(lipgloss.Center).
		Render(footerContent)

	// Apply footer styling
	return lipgloss.NewStyle().
		Background(lipgloss.Color("#0D1117")).
		BorderTop(true).
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.Color("#21262D")).
		Padding(1, 2).
		Width(f.width).
		Render(centeredContent)
}
