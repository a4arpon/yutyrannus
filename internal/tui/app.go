package tui

import (
	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"xiayun.xyz/yutyrannus/internal/styles"
	tuicomponents "xiayun.xyz/yutyrannus/internal/tui-components"
	tuiviews "xiayun.xyz/yutyrannus/internal/tui-views"
)

type Screen int

const (
	MainMenu Screen = iota
)

type keyMap struct {
	Up     key.Binding
	Down   key.Binding
	Enter  key.Binding
	Quit   key.Binding
	Help   key.Binding
}

func (k keyMap) ShortHelp() []key.Binding {
	return []key.Binding{k.Up, k.Down, k.Enter, k.Quit}
}

func (k keyMap) FullHelp() [][]key.Binding {
	return [][]key.Binding{
		{k.Up, k.Down},
		{k.Enter, k.Quit},
	}
}

var keys = keyMap{
	Up: key.NewBinding(
		key.WithKeys("up", "k"),
		key.WithHelp("↑/k", "up"),
	),
	Down: key.NewBinding(
		key.WithKeys("down", "j"),
		key.WithHelp("↓/j", "down"),
	),
	Enter: key.NewBinding(
		key.WithKeys("enter"),
		key.WithHelp("enter", "select"),
	),
	Quit: key.NewBinding(
		key.WithKeys("q", "esc", "ctrl+c"),
		key.WithHelp("esc/q", "quit"),
	),
	Help: key.NewBinding(
		key.WithKeys("?"),
		key.WithHelp("?", "help"),
	),
}

type Model struct {
	keys        keyMap
	help        help.Model
	menu        *tuiviews.MenuView
	footer      *tuicomponents.Footer
	currentScreen Screen
	width       int
	height      int
	ready       bool
}

func NewModel() Model {
	return Model{
		keys:          keys,
		help:          help.New(),
		menu:          tuiviews.NewMenuView(),
		footer:        tuicomponents.NewFooter(),
		currentScreen: MainMenu,
	}
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		headerHeight := 3
		footerHeight := 4

		m.width = msg.Width
		m.height = msg.Height
		m.menu.SetSize(msg.Width, msg.Height-headerHeight-footerHeight)
		m.footer.SetWidth(msg.Width)
		m.help.Width = msg.Width

		if !m.ready {
			m.ready = true
		}

	case tea.KeyMsg:
		switch {
		case key.Matches(msg, m.keys.Quit):
			return m, tea.Quit
		case key.Matches(msg, m.keys.Help):
			m.help.ShowAll = !m.help.ShowAll
		case key.Matches(msg, m.keys.Up):
			m.menu.MoveUp()
		case key.Matches(msg, m.keys.Down):
			m.menu.MoveDown()
		case key.Matches(msg, m.keys.Enter):
			_ = m.menu.SelectedIndex
		}
	}

	return m, nil
}

func (m Model) View() string {
	if !m.ready {
		return "\n  Initializing..."
	}

	// Header
	header := styles.HeaderStyle.
		Width(m.width).
		Render("🦖 Yutyrannus - Download Manager Utility")

	// Main content based on screen
	var content string
	switch m.currentScreen {
	case MainMenu:
		content = m.menu.View()
	}

	// Footer
	footer := m.footer.View()

	// Combine all sections
	return lipgloss.JoinVertical(
		lipgloss.Left,
		header,
		content,
		footer,
	)
}
