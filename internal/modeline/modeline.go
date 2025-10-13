package modeline

import (
	"strconv"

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
	p := paginator.New(paginator.WithTotalPages(3))
	p.Type = paginator.Dots
	// p.ActiveDot = lipgloss.NewStyle().Foreground(lipgloss.AdaptiveColor{Light: "235", Dark: "252"}).Render("•")
	// p.InactiveDot = lipgloss.NewStyle().Foreground(lipgloss.AdaptiveColor{Light: "250", Dark: "238"}).Render("•")
	p.ActiveDot = lipgloss.NewStyle().PaddingRight(1).Render("▴")
	p.InactiveDot = lipgloss.NewStyle().Render("•")
	p.Page = 1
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

func (m Model) View() string {
	status := lipgloss.NewStyle().
		// Foreground(lipgloss.Color("#3e7e5f")).
		// Foreground(lipgloss.Color("#111")).
		Background(lipgloss.Color("#337bda")).
		Bold(true).
		Padding(0, 1).
		Render(m.status)
	pid := lipgloss.NewStyle().
		// Foreground(lipgloss.Color("#98be65")).
		// Foreground(lipgloss.Color("#111")).
		Background(lipgloss.Color("#337bda")).
		Padding(0, 1).
		Render(strconv.Itoa(m.pid))
	leftWidth := m.width - (lipgloss.Width(status) + lipgloss.Width(pid))
	paginator := lipgloss.PlaceHorizontal(leftWidth, lipgloss.Center, m.paginator.View())
	paginator = lipgloss.NewStyle().
		// Foreground(lipgloss.Color("#98be65")).
		// Foreground(lipgloss.Color("#111")).
		Background(lipgloss.Color("#337bda")).
		Render(paginator)

	return lipgloss.JoinHorizontal(lipgloss.Center, status, paginator, pid)
}
