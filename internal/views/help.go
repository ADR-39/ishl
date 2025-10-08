package views

import (
	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	lipglossv1 "github.com/charmbracelet/lipgloss"
	lipgloss "github.com/charmbracelet/lipgloss/v2"
)

///////////////////////////////////////////////////////////////////////////////
//                                   KeyMap                                  //
///////////////////////////////////////////////////////////////////////////////

type KeyMap interface {
	help.KeyMap          // TODO remove this
	Keys() []key.Binding // TODO change to [][]key.Bindings (categories, maybe even with title)
}

type TopLevelKeyMap struct {
	Push     key.Binding // dynamic keymap
	PushBack key.Binding // action

	Edit     key.Binding // dynamic keymap
	EditBack key.Binding // action

	Enable   key.Binding // dynamic keymap
	Redirect key.Binding // keymap
	History  key.Binding // keymap
}

func (k TopLevelKeyMap) FullHelp() [][]key.Binding {
	return [][]key.Binding{
		k.ShortHelp(),
	}
}

func (k TopLevelKeyMap) ShortHelp() []key.Binding {
	return []key.Binding{
		k.Push,
		k.PushBack,

		k.Edit,
		k.EditBack,

		k.Enable,
		k.Redirect,
		k.History,
	}
}

func (k TopLevelKeyMap) Keys() []key.Binding {
	return k.ShortHelp()
}

var TopLevelKeys = TopLevelKeyMap{
	Push: key.NewBinding(
		key.WithKeys("p"),
		key.WithHelp("p", "push command"),
	),
	PushBack: key.NewBinding(
		key.WithKeys("P"),
		key.WithHelp("P", "push command back"),
	),
	Edit: key.NewBinding(
		key.WithKeys("e"),
		key.WithHelp("e", "edit command"),
	),
	EditBack: key.NewBinding(
		key.WithKeys("E"),
		key.WithHelp("E", "edit last command"),
	),
	History: key.NewBinding(
		key.WithKeys("h"),
		key.WithHelp("h", "history"),
	),
}

type DynKeyMap []key.Binding

func NewPushKeyMap() DynKeyMap {
	return DynKeyMap{
		key.NewBinding(
			key.WithKeys("1"),
			key.WithHelp("1", "echo some basic command"),
		),
		key.NewBinding(
			key.WithKeys("2"),
			key.WithHelp("2", "echo some another command"),
		),
		key.NewBinding(
			key.WithKeys("3"),
			key.WithHelp("3", "echo yet another command"),
		),
	}
}

func (k DynKeyMap) ShortHelp() []key.Binding {
	return k
}

func (k DynKeyMap) FullHelp() [][]key.Binding {
	return [][]key.Binding{
		k.ShortHelp(),
	}
}

func (k DynKeyMap) Keys() []key.Binding {
	return k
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
