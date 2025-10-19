package main

import (
	"ishl/internal/help"
	"ishl/internal/textinput"

	tea "github.com/charmbracelet/bubbletea"
)

var (
	nilKeyMap = func() (help.KeyMap, tea.Cmd) { return nil, nil }
	cmdKeyMap = func(cmds ...tea.Cmd) func() (help.KeyMap, tea.Cmd) {
		return func() (help.KeyMap, tea.Cmd) {
			return nil, tea.Batch(cmds...)
		}
	}
	rootKeyMapFactory = leaderKeyMap
)

func leaderKeyMap() (help.KeyMap, tea.Cmd) {
	return help.KeyMap{
		help.KeyAssoc{
			Key:    "alt+ ",
			Desc:   "leader",
			Action: newHelpKeyMap,
		},
	}, nil
}

func newHelpKeyMap() (help.KeyMap, tea.Cmd) {
	km := help.KeyMap{
		help.KeyAssoc{
			Key:    "g",
			Desc:   "page",
			Action: newPageKeyMap,
		},
		help.KeyAssoc{
			Key:    "|",
			Desc:   "pipe",
			Action: newPipeKeyMap,
		},
		help.KeyAssoc{
			Key:    "l",
			Desc:   "pile",
			Action: newPileKeyMap,
		},
		help.KeyAssoc{
			Key:    "h",
			Desc:   "history",
			Action: newHistoryKeyMap,
		},
		help.KeyAssoc{
			Key:    "q",
			Desc:   "quit",
			Action: newQuitKeyMap,
		},
	}
	return km, nil
}

// DEPRECATED history is a pile
func newHistoryKeyMap() (help.KeyMap, tea.Cmd) {
	km := help.KeyMap{
		help.KeyAssoc{
			Key:    "r",
			Desc:   "redirect",
			Action: nilKeyMap,
		},
		help.KeyAssoc{
			Key:    "s",
			Desc:   "select pile",
			Action: nilKeyMap,
		},
		help.KeyAssoc{
			Key:    "l",
			Desc:   "list pages",
			Action: nilKeyMap,
		},
	}
	return km, nil
}

func newPipeKeyMap() (help.KeyMap, tea.Cmd) {
	km := help.KeyMap{
		help.KeyAssoc{
			Key:    "e",
			Desc:   "enable",
			Action: nilKeyMap,
		},
		help.KeyAssoc{
			Key:    "E",
			Desc:   "disable",
			Action: nilKeyMap,
		},
		help.KeyAssoc{
			Key:    "d",
			Desc:   "delete",
			Action: nilKeyMap,
		},
		help.KeyAssoc{
			Key:    "p",
			Desc:   "push",
			Action: nilKeyMap,
		},
	}
	return km, nil
}

func newCurrentPageKeyMap() (help.KeyMap, tea.Cmd) {
	km := help.KeyMap{
		help.KeyAssoc{
			Key:    "y",
			Desc:   "yank",
			Action: nilKeyMap,
		},
		help.KeyAssoc{
			Key:    "e",
			Desc:   "edit",
			Action: cmdKeyMap(textinput.ToggleTextinput),
		},
		help.KeyAssoc{
			Key:    "x",
			Desc:   "re-execute",
			Action: nilKeyMap,
		},
		help.KeyAssoc{
			Key:    "v",
			Desc:   "view",
			Action: nilKeyMap,
		},
		help.KeyAssoc{
			Key:    "c",
			Desc:   "clone",
			Action: nilKeyMap,
		},
		help.KeyAssoc{
			Key:    "C",
			Desc:   "clone with name",
			Action: nilKeyMap,
		},
		help.KeyAssoc{
			Key:    "o",
			Desc:   "opened files",
			Action: nilKeyMap,
		},
		help.KeyAssoc{
			Key:    "r",
			Desc:   "redirect",
			Action: nilKeyMap,
		},
	}
	return km, nil
}

func newQuitKeyMap() (help.KeyMap, tea.Cmd) {
	km := help.KeyMap{
		help.KeyAssoc{
			Key:    "q",
			Desc:   "quit",
			Action: cmdKeyMap(tea.Quit),
		},
		help.KeyAssoc{
			Key:    "w",
			Desc:   "wrap",
			Action: nilKeyMap,
		},
	}
	return km, nil
}

func newPileKeyMap() (help.KeyMap, tea.Cmd) {
	km := help.KeyMap{
		help.KeyAssoc{
			Key:    "s",
			Desc:   "select pile",
			Action: cmdKeyMap(makePileCmd(selectPile)),
		},
		help.KeyAssoc{
			Key:    "n",
			Desc:   "new pile",
			Action: cmdKeyMap(makePileCmd(addPile)),
		},
		help.KeyAssoc{
			Key:    "r",
			Desc:   "rename pile",
			Action: cmdKeyMap(makePileCmd(renamePile)),
		},
		help.KeyAssoc{
			Key:    "d",
			Desc:   "delete pile",
			Action: cmdKeyMap(makePileCmd(deletePile)),
		},
		help.KeyAssoc{
			Key:    "m",
			Desc:   "mark pile persistent",
			Action: cmdKeyMap(makePileCmd(markPilePersistent)),
		},
	}
	return km, nil
}

func newPageKeyMap() (help.KeyMap, tea.Cmd) {
	km := help.KeyMap{
		help.KeyAssoc{
			Key:    "s",
			Desc:   "select page",
			Action: cmdKeyMap(makePageCmd(selectPage)),
		},
		help.KeyAssoc{
			Key:    "e",
			Desc:   "edit",
			Action: cmdKeyMap(textinput.ToggleTextinput),
		},
		help.KeyAssoc{
			Key:    "n",
			Desc:   "new page",
			Action: cmdKeyMap(makePageCmd(addPage)),
		},
		help.KeyAssoc{
			Key:    "0",
			Desc:   "first page",
			Action: nilKeyMap,
		},
		help.KeyAssoc{
			Key:    "$",
			Desc:   "last page",
			Action: nilKeyMap,
		},
		help.KeyAssoc{
			Key:    "l",
			Desc:   "next page",
			Action: cmdKeyMap(makePageCmd(selectNextPage)),
		},
		help.KeyAssoc{
			Key:    "h",
			Desc:   "previous page",
			Action: cmdKeyMap(makePageCmd(selectPrevPage)),
		},
		help.KeyAssoc{
			Key:    "r",
			Desc:   "resize page",
			Action: cmdKeyMap(makePageCmd(resizePage)),
		},
		help.KeyAssoc{
			Key:    "d",
			Desc:   "delete page",
			Action: cmdKeyMap(makePageCmd(deletePage)),
		},
		help.KeyAssoc{
			Key:    "S",
			Desc:   "stash page",
			Action: cmdKeyMap(makePageCmd(stashPage)),
		},
	}
	return km, nil
}
