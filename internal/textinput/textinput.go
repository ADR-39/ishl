package textinput

import (
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss/v2"
)

const (
// style :=
)

type Model struct {
	textinput.Model
	width   int
	visible bool
}

type toggleTextinputMsg struct{}

func ToggleTextinput() tea.Msg {
	return toggleTextinputMsg{}
}

func New() Model {
	return Model{Model: textinput.New()}
}

func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	var cmd tea.Cmd
	m.Model, cmd = m.Model.Update(msg)

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
	case toggleTextinputMsg:
		m.visible = !m.visible
		if m.visible {
			m.Model.Focus()
		} else {
			m.Model.Blur()
		}
		return m, cmd
	}

	return m, cmd
}

func (m Model) View() string {
	if !m.visible {
		return ""
	}

	return lipgloss.NewStyle().
		Border(lipgloss.NormalBorder(), false, false, true).
		Background(lipgloss.Color("#121212")).
		Padding(0, 1).
		Width(m.width).
		Render(m.Model.View())
}
