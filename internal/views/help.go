package views

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	lipglossv1 "github.com/charmbracelet/lipgloss"
	lipgloss "github.com/charmbracelet/lipgloss/v2"
)

///////////////////////////////////////////////////////////////////////////////
//                                   KeyMap                                  //
///////////////////////////////////////////////////////////////////////////////

type KeyMap []KeyAssoc

type KeyMapFactory func() KeyMap

type KeyAssoc struct {
	Key    string
	Desc   string
	Action KeyMapFactory
}

///////////////////////////////////////////////////////////////////////////////
//                                 HelpModel                                 //
///////////////////////////////////////////////////////////////////////////////

type Styles struct {
	modalStyle lipgloss.Style
	titleStyle lipgloss.Style
	bodyStyle  lipgloss.Style
}

// Model contains the state of the help view.
type HelpModel struct {
	topKeyMapFactory KeyMapFactory
	curKeyMap        KeyMap
	desc             string
	Width, Height    int
	separator        string
	ellipsis         string
	visible          bool
	styles           Styles
}

// NewHelpModel a factory function, returns new helpModel
func NewHelpModel(f KeyMapFactory) HelpModel {
	styles := defaultStyles()
	return HelpModel{
		separator:        " | ",
		ellipsis:         "…",
		styles:           styles,
		topKeyMapFactory: f,
		curKeyMap:        f(),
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

func (m HelpModel) Init() tea.Cmd {
	return nil
}

func (m HelpModel) Update(msg tea.Msg) (HelpModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.Width = msg.Width
		m.Height = msg.Height
		return m, nil
	case tea.KeyMsg:
		for _, k := range m.curKeyMap {
			if msg.String() == k.Key {
				m.visible = true
				m.desc = k.Desc
				m.curKeyMap = k.Action()
				if m.curKeyMap == nil {
					m.desc = ""
					m.curKeyMap = m.topKeyMapFactory()
					m.visible = false
				}
				return m, nil
			}
		}

		m.desc = ""
		m.curKeyMap = m.topKeyMapFactory()
		m.visible = false
	}

	return m, nil
}

func (m HelpModel) View() string {
	if !m.visible {
		return ""
	}

	if m.desc == "" {
		m.desc = "help"
	}

	var builder strings.Builder
	for _, k := range m.curKeyMap {
		builder.WriteString(fmt.Sprintf("%s: %s\n", k.Key, k.Desc))
	}

	centeredTitle := lipgloss.PlaceHorizontal(
		m.Width, // or just 30?
		lipgloss.Center,
		m.styles.titleStyle.Render(m.desc),
	)

	styledBody := m.styles.bodyStyle.Render(builder.String())
	content := lipgloss.JoinVertical(lipgloss.Left, centeredTitle, styledBody)
	modal := m.styles.modalStyle.Render(content)

	return modal
}
