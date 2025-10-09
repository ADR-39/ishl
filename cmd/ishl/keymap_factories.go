package main

import "ishl/internal/help"

var (
	nilKeyMap         = func() help.KeyMap { return nil }
	rootKeyMapFactory = newHelpKeyMap
)

func newHelpKeyMap() help.KeyMap {
	return help.KeyMap{
		help.KeyAssoc{
			Key:    "p",
			Desc:   "page",
			Action: newPageKeyMap,
		},
		help.KeyAssoc{
			Key:    "|",
			Desc:   "pipe",
			Action: newPipeKeyMap,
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
		help.KeyAssoc{
			Key:    "?",
			Desc:   "help",
			Action: newHelpKeyMap,
		},
	}
}

func newHistoryKeyMap() help.KeyMap {
	return help.KeyMap{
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
}

func newPipeKeyMap() help.KeyMap {
	return help.KeyMap{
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
}

func newPageKeyMap() help.KeyMap {
	return help.KeyMap{
		help.KeyAssoc{
			Key:    "y",
			Desc:   "yank",
			Action: nilKeyMap,
		},
		help.KeyAssoc{
			Key:    "e",
			Desc:   "edit",
			Action: nilKeyMap,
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
}

func newQuitKeyMap() help.KeyMap {
	return help.KeyMap{
		help.KeyAssoc{
			Key:    "q",
			Desc:   "quit",
			Action: nilKeyMap,
		},
		help.KeyAssoc{
			Key:    "w",
			Desc:   "wrap",
			Action: nilKeyMap,
		},
	}
}
