package tuiviews

import (
	"fmt"

	"github.com/charmbracelet/lipgloss"
)

type MenuItem struct {
	Number      int
	Title       string
	Description string
}

type MenuView struct {
	width         int
	height        int
	items         []MenuItem
	SelectedIndex int
}

func NewMenuView() *MenuView {
	items := []MenuItem{
		{Number: 1, Title: "YouTube Video Downloader", Description: "Download videos and playlists from YouTube"},
		{Number: 2, Title: "Aria Download Manager", Description: "High-speed parallel downloads with aria2c"},
		{Number: 3, Title: "Media Converter", Description: "Convert media files with FFmpeg presets"},
		{Number: 4, Title: "M3U8 Downloader", Description: "Download and extract M3U8 streams"},
		{Number: 5, Title: "Settings", Description: "Configure application settings and paths"},
		{Number: 6, Title: "Core Extensions", Description: "Install and manage core dependencies"},
	}

	return &MenuView{
		items:         items,
		SelectedIndex: 0,
	}
}

func (m *MenuView) SetSize(width, height int) {
	m.width = width
	m.height = height
}

func (m *MenuView) MoveUp() {
	if m.SelectedIndex > 0 {
		m.SelectedIndex--
	}
}

func (m *MenuView) MoveDown() {
	if m.SelectedIndex < len(m.items)-1 {
		m.SelectedIndex++
	}
}

func (m *MenuView) View() string {
	// Render menu items
	var menuItems []string

	for i, item := range m.items {
		numberStyle := lipgloss.NewStyle().
			Foreground(lipgloss.Color("#06B6D4")).
			Bold(true).
			Width(4)

		number := numberStyle.Render(fmt.Sprintf("%d.", item.Number))

		var title string
		if i == m.SelectedIndex {
			title = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#FFFFFF")).
				Background(lipgloss.Color("#7C3AED")).
				Padding(0, 1).
				Bold(true).
				Render(item.Title)
		} else {
			title = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#F9FAFB")).
				Padding(0, 1).
				Render(item.Title)
		}

		menuItem := lipgloss.JoinHorizontal(
			lipgloss.Left,
			number,
			title,
		)

		menuItems = append(menuItems, menuItem)
	}

	// Build menu content
	menuContent := lipgloss.JoinVertical(
		lipgloss.Left,
		menuItems...,
	)

	// Help text
	helpText := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#6B7280")).
		MarginTop(2).
		Render("↑/↓ Navigate • Enter Select • Esc Exit")

	// Exit hint
	exitHint := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#EF4444")).
		Render("Esc. Exit App")

	// Combine everything
	content := lipgloss.JoinVertical(
		lipgloss.Left,
		menuContent,
		"",
		helpText,
		"",
		exitHint,
	)

	// Add border
	bordered := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#7C3AED")).
		Padding(2, 4).
		Render(content)

	return lipgloss.Place(
		m.width,
		m.height,
		lipgloss.Center,
		lipgloss.Center,
		bordered,
	)
}
