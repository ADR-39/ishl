package modeline

import (
	"ishl/internal/page"

	"github.com/charmbracelet/bubbles/paginator"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type Model struct {
	width     int
	status    string
	paginator paginator.Model
	pid       int
	// timer
}

func New() Model {
	p := paginator.New()
	return Model{
		status:    "Running",
		paginator: p,
		pid:       1241,
	}
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
	}

	return m, nil
}

func (m Model) View(pl *page.Pile) string {
	status := lipgloss.NewStyle().
		// Foreground(lipgloss.Color("#3e7e5f")).
		// Foreground(lipgloss.Color("#111")).
		Background(lipgloss.Color("#666")).
		Bold(true).
		Padding(0, 1).
		Render(m.status)
	pile := lipgloss.NewStyle().
		// Foreground(lipgloss.Color("#98be65")).
		// Foreground(lipgloss.Color("#111")).
		Background(lipgloss.Color("#666")).
		Padding(0, 1).
		Render(pl.ViewName())
	leftWidth := m.width - (lipgloss.Width(status) + lipgloss.Width(pile))

	m.paginator.TotalPages = len(pl.Pages)
	m.paginator.Page = pl.SelectedPage()
	paginator := lipgloss.PlaceHorizontal(leftWidth, lipgloss.Center, m.paginator.View())
	paginator = lipgloss.NewStyle().
		// Foreground(lipgloss.Color("#98be65")).
		// Foreground(lipgloss.Color("#111")).
		Background(lipgloss.Color("#666")).
		Render(paginator)

	return lipgloss.JoinHorizontal(lipgloss.Center, status, paginator, pile)
}
