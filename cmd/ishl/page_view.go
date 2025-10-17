package main

import (
	"slices"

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
	pile := &m.piles[m.selectedPile]
	p := newPage(withMockData("man man"))
	pile.Pages = append(pile.Pages, p)
	pile.pageRange.addPage(pile, len(pile.Pages)-1, m.width)

	return nil
}

func (m *model) selectPage() tea.Cmd {
	// TODO how to represent the pages? by index!?
	return nil
}

func (m *model) selectNextPage() tea.Cmd {
	pl := &m.piles[m.selectedPile]
	pl.selectedPage++
	pl.pageRange.selectPage(pl)
	return nil
}

func (m *model) selectPrevPage() tea.Cmd {
	pl := &m.piles[m.selectedPile]
	pl.selectedPage--
	pl.pageRange.selectPage(pl)
	return nil
}

func (m *model) deletePage() tea.Cmd {
	pl := &m.piles[m.selectedPile]
	deletedWidth := pl.CurrentPage().output.Width
	pl.Pages = slices.Delete(pl.Pages, pl.selectedPage, pl.selectedPage+1)
	// TODO handle only single page case
	if pl.selectedPage > 0 {
		pl.selectedPage--
	}
	if len(pl.Pages) > 0 {
		pl.pageRange.deletePage(pl, deletedWidth)
	}
	return nil
}

func (m *model) stashPage() tea.Cmd {
	// TODO
	return nil
}

func (m *model) centerPage() tea.Cmd {
	// TODO
	return nil
}

func (m *model) resizePage() tea.Cmd {
	// TODO keymap with 1-9 steps, +, - keys
	// with threshold in maxWidth and minWidth
	pile := &m.piles[m.selectedPile]
	if len(pile.Pages) > 0 {
		pile.CurrentPage().output.Width += 8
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
