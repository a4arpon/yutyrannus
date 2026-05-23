package tuiviews

import (
	"github.com/charmbracelet/lipgloss"
)

type WelcomeView struct {
	width  int
	height int
}

func NewWelcomeView() *WelcomeView {
	return &WelcomeView{}
}

func (w *WelcomeView) SetSize(width, height int) {
	w.width = width
	w.height = height
}

func (w *WelcomeView) View() string {
	title := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#7C3AED")).
		MarginBottom(1).
		Padding(0, 1).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#7C3AED")).
		Render("🚀 Welcome to YT-Downloader")

	message := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#F9FAFB")).
		Render("Your all-in-one media downloader and converter")

	helpText := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#6B7280")).
		MarginTop(2).
		Render("Press 'q' to quit • Press '?' for help")

	content := lipgloss.JoinVertical(
		lipgloss.Center,
		title,
		"",
		message,
		"",
		helpText,
	)

	return lipgloss.Place(
		w.width,
		w.height,
		lipgloss.Center,
		lipgloss.Center,
		content,
	)
}
