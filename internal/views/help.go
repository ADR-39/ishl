package views

import (
	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/key"
)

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
