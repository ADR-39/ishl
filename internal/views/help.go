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

type KeyMapHandler struct {
	// REVIEW consider globalKeyMap for `q`, `?`, ...
	topKeyMapFactory KeyMapFactory
	curKeyMap        KeyMap
	desc             string
}

func newKeyMapHandler(f KeyMapFactory) KeyMapHandler {
	return KeyMapHandler{
		topKeyMapFactory: f,
		curKeyMap:        f(),
		desc:             "help",
	}
}

func (km *KeyMapHandler) reset() {
	km.desc = "help"
	km.curKeyMap = km.topKeyMapFactory()
}

func (km *KeyMapHandler) getAssoc(msg string) *KeyAssoc {
	for _, k := range km.curKeyMap {
		if msg == k.Key {
			return &k
		}
	}
	return nil
}

// handleKey handles the keymap logic for the entered key k.
//
// Post-conditions:
// - desc is not empty
// - curKeyMap is non-nil
func (km *KeyMapHandler) handleKey(k string) (ok bool) {
	if k := km.getAssoc(k); k != nil {
		if km.curKeyMap = k.Action(); km.curKeyMap != nil {
			return true
		}
	}

	km.reset()
	return false
}

// Model contains the state of the help view.
type HelpModel struct {
	keyMap        KeyMapHandler
	Width, Height int
	separator     string
	ellipsis      string
	visible       bool
	styles        Styles
}

// NewHelpModel a factory function, returns new helpModel
func NewHelpModel(f KeyMapFactory) HelpModel {
	styles := defaultStyles()
	return HelpModel{
		separator: " | ",
		ellipsis:  "…",
		styles:    styles,
		keyMap:    newKeyMapHandler(f),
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
		ok := m.keyMap.handleKey(msg.String())
		if !ok {
			m.visible = false
		} else {
			m.visible = true
		}
	}

	return m, nil
}

func (m HelpModel) View() string {
	if !m.visible {
		return ""
	}

	var builder strings.Builder
	for _, k := range m.keyMap.curKeyMap {
		builder.WriteString(fmt.Sprintf("%s: %s\n", k.Key, k.Desc))
	}

	centeredTitle := lipgloss.PlaceHorizontal(
		m.Width, // or just 30?
		lipgloss.Center,
		m.styles.titleStyle.Render(m.keyMap.desc),
	)

	styledBody := m.styles.bodyStyle.Render(builder.String())
	content := lipgloss.JoinVertical(lipgloss.Left, centeredTitle, styledBody)
	modal := m.styles.modalStyle.Render(content)

	return modal
}
