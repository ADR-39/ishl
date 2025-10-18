package help

import (
	"fmt"
	"strconv"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	lipglossv1 "github.com/charmbracelet/lipgloss"
	lipgloss "github.com/charmbracelet/lipgloss/v2"
)

///////////////////////////////////////////////////////////////////////////////
//                                   KeyMap                                  //
///////////////////////////////////////////////////////////////////////////////

type KeyMap []KeyAssoc

type KeyMapFactory func() (KeyMap, tea.Cmd)

type KeyAssoc struct {
	Key    string
	Desc   string
	Action KeyMapFactory
}

type DescActionPair struct {
	Desc   string
	Action KeyMapFactory
}

// type keyMapMsg []DescActionPair
type keyMapMsg struct {
	keyMap KeyMap
}

func RequestDyanmicKeyMap(data []DescActionPair) tea.Cmd {
	keyMap := make(KeyMap, 0, len(data))
	for i, d := range data {
		keyMap = append(keyMap, KeyAssoc{
			Key:    strconv.Itoa(i),
			Desc:   d.Desc,
			Action: d.Action,
		})
	}

	return func() tea.Msg {
		return keyMapMsg{keyMap: keyMap}
	}
}

func RequestKeyMap(keyMap KeyMap) tea.Cmd {
	return func() tea.Msg {
		return keyMapMsg{keyMap: keyMap}
	}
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
	curKeyMap, _ := f()

	return KeyMapHandler{
		topKeyMapFactory: f,
		curKeyMap:        curKeyMap,
		desc:             "help",
	}
}

func (km *KeyMapHandler) reset() {
	km.desc = "help"
	km.curKeyMap, _ = km.topKeyMapFactory()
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
func (km *KeyMapHandler) handleKey(k string) (ok bool, cmd tea.Cmd) {
	if k := km.getAssoc(k); k != nil {
		// TODO return 3rd arg `ok` from `Action` some keymaps are
		// built dynamically with the loop
		if km.curKeyMap, cmd = k.Action(); km.curKeyMap != nil {
			return true, cmd
		}
	}

	km.reset()
	return false, cmd
}

// Model contains the state of the help view.
type HelpModel struct {
	keyMap KeyMapHandler
	// REVIEW consider delete
	// Width, Height int
	separator string
	ellipsis  string
	visible   bool
	styles    Styles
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
			BorderForeground(lipglossv1.AdaptiveColor{Light: "#000000", Dark: "#0aa43e"}). // green border
			Height(10).
			Width(34).
			Padding(1, 0, 1, 0),

		// Style for the centered title text
		titleStyle: lipgloss.NewStyle().
			Bold(true).
			Underline(true).
			Align(lipgloss.Center).
			Width(30).
			PaddingBottom(1).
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
	var cmd tea.Cmd

	switch msg := msg.(type) {
	// REVIEW consider delete
	// case tea.WindowSizeMsg:
	// 	m.Width = msg.Width
	// 	m.Height = msg.Height
	// 	return m, nil
	case tea.KeyMsg:
		var ok bool
		ok, cmd = m.keyMap.handleKey(msg.String())
		if !ok {
			m.visible = false
		} else {
			m.visible = true
		}
	case keyMapMsg:
		m.visible = true
		m.keyMap.curKeyMap = msg.keyMap
	}

	return m, cmd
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
		0,
		lipgloss.Center,
		m.styles.titleStyle.Render(m.keyMap.desc),
	)

	styledBody := m.styles.bodyStyle.Render(builder.String())
	content := lipgloss.JoinVertical(lipgloss.Left, centeredTitle, styledBody)
	modal := m.styles.modalStyle.Render(content)

	return modal
}
