package main

import tea "github.com/charmbracelet/bubbletea"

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
	pile := &m.piles[m.selectedPile]
	pile.Pages = append(pile.Pages, newPage(withMockData("man man")))

	return nil
}

func (m *model) selectPage() tea.Cmd {
	// TODO how to represent the pages? by index!?
	return nil
}

func (m *model) selectNextPage() tea.Cmd {
	m.selectedPage++
	return nil
}

func (m *model) selectPrevPage() tea.Cmd {
	m.selectedPage--
	return nil
}

func (m *model) deletePage() tea.Cmd {
	// TODO
	return nil
}

func (m *model) stashPage() tea.Cmd {
	// TODO
	return nil
}

func (m *model) resizePage() tea.Cmd {
	// TODO keymap with 1-9 steps, +, - keys
	// with threshold in maxWidth and minWidth
	pages := &m.piles[m.selectedPile].Pages
	if len(*pages) > 0 {
		(*pages)[m.selectedPage].output.Width += 8
	}
	return nil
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
