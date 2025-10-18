package main

import (
	"ishl/internal/help"

	tea "github.com/charmbracelet/bubbletea"
)

// Msg ////////////////////////////////////////////////////////////////////////
type pageCmd int8

const (
	selectPage pageCmd = iota
	selectNextPage
	selectPrevPage
	movePageNext
	movePagePrev
	addPage
	deletePage
	resizePage
	stashPage
)

type pageMsg struct {
	cmd pageCmd
}

// Cmd ////////////////////////////////////////////////////////////////////////
func makePageCmd(p pageCmd) func() tea.Msg {
	return func() tea.Msg {
		return pageMsg{p}
	}
}

// Page methods ///////////////////////////////////////////////////////////////
func (m *model) addPage() tea.Cmd {
	m.CurrentPile().addPage()
	return nil
}

func (m *model) selectPage() tea.Cmd {
	// TODO how to represent the pages? by index!?
	return nil
}

func (m *model) selectNextPage() tea.Cmd {
	m.CurrentPile().selectNextPage()
	return nil
}

func (m *model) selectPrevPage() tea.Cmd {
	m.CurrentPile().selectPrevPage()
	return nil
}

func (m *model) deletePage() tea.Cmd {
	m.CurrentPile().deletePage()
	return nil
}

func (m *model) stashPage() tea.Cmd {
	// TODO
	return nil
}

func (m *model) centerPage() tea.Cmd {
	m.CurrentPile().centerPage()

	return nil
}

func (m *model) resizePage() tea.Cmd {
	pl := m.CurrentPile()
	km := help.KeyMap{
		help.KeyAssoc{
			Key:  "+",
			Desc: "increment width",
			Action: func() (help.KeyMap, tea.Cmd) {
				pl.resizePage(8)
				return nil, nil
			},
		},
		help.KeyAssoc{
			Key:  "-",
			Desc: "decrement width",
			Action: func() (help.KeyMap, tea.Cmd) {
				pl.resizePage(-8)
				return nil, nil
			},
		},
	}

	return help.RequestKeyMap(km)
}

func (m *model) handlePageCmds(msg pageMsg) tea.Cmd {
	var tCmd tea.Cmd
	switch msg.cmd {
	case addPage:
		tCmd = m.addPage()
	case resizePage:
		tCmd = m.resizePage()
	case selectPage:
		tCmd = m.selectPage()
	case selectNextPage:
		tCmd = m.selectNextPage()
	case selectPrevPage:
		tCmd = m.selectPrevPage()
	case stashPage:
		tCmd = m.stashPage()
	case deletePage:
		tCmd = m.deletePage()
	}

	return tCmd
}
