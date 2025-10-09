package main

import (
	"ishl/internal/help"
	"os"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss/v2"
)

// Model represents the state of our TUI application.
type model struct {
	width, height int
	viewport      viewport.Model
	help          help.HelpModel
}

func initialModel() model {
	vp := viewport.New(0, 0)

	vp.SetContent("CONTENT")
	return model{
		help:     help.NewHelpModel(rootKeyMapFactory),
		viewport: vp,
	}
}

// Init initializes the application and determines the dark mode setting.
func (m model) Init() tea.Cmd {
	return tea.EnterAltScreen
}

// Update handles incoming messages (events) and updates the model state.
func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var vpCmd tea.Cmd
	m.viewport, vpCmd = m.viewport.Update(msg)

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c", "esc":
			return m, tea.Quit
		// case "p":
		// 	m.help, hCmd = m.help.Update(views.TogglePushHelpMsg{})
		// 	return m, tea.Batch(vpCmd, hCmd)
		default:
			// TODO timer?
			var hCmd tea.Cmd
			m.help, hCmd = m.help.Update(msg)
			return m, tea.Batch(vpCmd, hCmd)
		}

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

		m.viewport.Height = msg.Height
		m.viewport.Width = msg.Width
	}
	return m, vpCmd
}

func (m model) View() string {
	viewportContent := m.viewport.View()
	helpView := m.help.View()

	var finalContent string
	if helpView != "" {
		helpWidth := lipgloss.Width(helpView)
		helpHeight := lipgloss.Height(helpView)

		x := max(0, (m.width/2)-(helpWidth/2))
		y := max(0, (m.height/2)-(helpHeight/2))

		canvas := lipgloss.NewCanvas(
			lipgloss.NewLayer(viewportContent).X(0).Y(0),
			lipgloss.NewLayer(helpView).X(x).Y(y),
		)
		finalContent = lipgloss.NewStyle().Width(m.width).Height(m.height).Render(canvas.Render())
	} else {
		finalContent = lipgloss.NewStyle().Width(m.width).Height(m.height).Render(viewportContent)
	}

	return finalContent
}

func main() {
	p := tea.NewProgram(initialModel())
	if _, err := p.Run(); err != nil {
		lipgloss.Printf("Could not start program :(\n%v\n", err)
		os.Exit(1)
	}
}
