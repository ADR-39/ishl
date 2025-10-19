package main

import (
	"ishl/internal/help"
	"ishl/internal/page"
	"slices"

	tea "github.com/charmbracelet/bubbletea"
)

// Msg ////////////////////////////////////////////////////////////////////////
type pileCmd int8

const (
	selectPile pileCmd = iota
	addPile
	deletePile
	renamePile
	markPilePersistent
)

type pileMsg struct {
	cmd pileCmd
}

// Cmd ////////////////////////////////////////////////////////////////////////

func makePileCmd(p pileCmd) func() tea.Msg {
	return func() tea.Msg {
		return pileMsg{p}
	}
}

// Pile methods ////////////////////////////////////////////////////////////////////

func (m *model) addPile() tea.Cmd {
	pile := page.NewPile(
		page.WithPileRandomName(),
	)
	pile.FrameHeight = m.height - 3
	pile.FrameWidth = m.width

	// TODO: pile must be unique
	m.piles.piles = append(m.piles.piles, *pile)

	return nil
}

func (m *model) handlePileCmds(msg pileMsg) tea.Cmd {
	var tCmd tea.Cmd
	switch msg.cmd {
	case addPile:
		tCmd = m.addPile()
	case selectPile:
		tCmd = m.selectPile()
	case deletePile:
		tCmd = m.deletePile()
	case markPilePersistent:
		tCmd = m.markPilePersistent()
		// case renamePile:
		// 	tCmd = m.RenamePile()
	}

	return tCmd
}

func (m *model) selectPile() tea.Cmd {
	data := make([]help.DescActionPair, 0, len(m.piles.piles))
	for i, p := range m.piles.piles {
		if i == m.piles.selectedPile {
			continue
		}
		data = append(data, help.DescActionPair{
			Desc: p.ViewName(),
			Action: func() (help.KeyMap, tea.Cmd) {
				m.CurrentPile().FrameWidth = m.width
				m.CurrentPile().FrameHeight = m.height - 3
				m.piles.selectedPile = i
				return nil, nil
			},
		})
	}

	return help.RequestDyanmicKeyMap(data)
}

func (m *model) deletePile() tea.Cmd {
	data := make([]help.DescActionPair, 0, len(m.piles.piles))
	for i, p := range m.piles.piles {
		if i == m.piles.selectedPile {
			continue
		}
		data = append(data, help.DescActionPair{
			Desc: p.ViewName(),
			Action: func() (help.KeyMap, tea.Cmd) {
				m.piles.piles = slices.Delete(m.piles.piles, i, i+1)
				return nil, nil
			},
		})
	}

	return help.RequestDyanmicKeyMap(data)
}

func (m *model) renamePile() {
	// TODO need another modal model for this.. delay for later
}

func (m *model) markPilePersistent() tea.Cmd {
	m.CurrentPile().Persistent = true

	return nil
}
