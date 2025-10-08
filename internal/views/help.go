package views

import (
	tea "github.com/charmbracelet/bubbletea"
	lipglossv1 "github.com/charmbracelet/lipgloss"
	lipgloss "github.com/charmbracelet/lipgloss/v2"
)

type Styles struct {
	modalStyle lipgloss.Style
	titleStyle lipgloss.Style
	bodyStyle  lipgloss.Style
}

// Model contains the state of the help view.
type HelpModel struct {
	Width, Height int
	separator     string
	ellipsis      string
	visible       bool
	styles        Styles
}

// newHelpModel a factory function, returns new helpModel
func NewHelpModel() HelpModel {
	styles := defaultStyles()
	return HelpModel{
		separator: " | ",
		ellipsis:  "…",
		styles:    styles,
	}
}

func defaultStyles() Styles {
	return Styles{
		modalStyle: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipglossv1.AdaptiveColor{Light: "#000000", Dark: "#12488b"}). // blue border
			Height(10).
			Width(34).
			Padding(2, 0, 2, 0),

		// Style for the centered title text
		titleStyle: lipgloss.NewStyle().
			Bold(true).
			Underline(true).
			Align(lipgloss.Center).
			Width(30).
			PaddingLeft(4).
			PaddingBottom(2).
			Foreground(lipglossv1.AdaptiveColor{Light: "#000000", Dark: "#ecbe7b"}), // yellow title

		// Style for the keybinding text (left-aligned)
		bodyStyle: lipgloss.NewStyle().
			Width(30).
			PaddingLeft(4),
	}

}

type ToggleHelpMsg struct{}

func ToggleHelp() tea.Cmd {
	return func() tea.Msg {
		return ToggleHelpMsg{}
	}
}

func (m HelpModel) Init() tea.Cmd {
	return nil
}

func (m HelpModel) Update(msg tea.Msg) (HelpModel, tea.Cmd) {
	switch msg := msg.(type) {
	case ToggleHelpMsg:
		m.visible = !m.visible
		return m, nil
	case tea.WindowSizeMsg:
		m.Width = msg.Width
		m.Height = msg.Height
		return m, nil
	}

	return m, nil
}

func (m HelpModel) View() string {
	if !m.visible {
		return ""
	}

	titleText := "Top-level Help"

	// TODO: swap with keyMap param
	text := `p:  push
e:  edit
w:  wrap
y:  yank
r:  redirect
h:  history
f:  files
d:  disable

q:  quit
`

	centeredTitle := lipgloss.PlaceHorizontal(
		m.Width, // or just 30?
		lipgloss.Center,
		m.styles.titleStyle.Render(titleText),
	)

	styledBody := m.styles.bodyStyle.Render(text)
	content := lipgloss.JoinVertical(lipgloss.Left, centeredTitle, styledBody)
	modal := m.styles.modalStyle.Render(content)

	return modal
}
