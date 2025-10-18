package main

import (
	"ishl/internal/help"
	"ishl/internal/page"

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
func requestSelectPileCmd() tea.Msg {
	return pileMsg{cmd: selectPile}
}

func requestAddPileCmd() tea.Msg {
	return pileMsg{cmd: addPile}
}

func requestDeletePileMsg() tea.Msg {
	return pileMsg{cmd: deletePile}
}

func requestRenamePileMsg() tea.Msg {
	return pileMsg{cmd: renamePile}
}

func requestMarkPersistentPileMsg() tea.Msg {
	return pileMsg{cmd: markPilePersistent}
}

// Pile methods ////////////////////////////////////////////////////////////////////
func (m *model) AddPile() tea.Cmd {
	pile := page.NewPile(
		page.WithPileRandomName(),
	)

	// TODO: pile must be unique
	m.piles = append(m.piles, *pile)

	return nil
}

func (m *model) SelectPile() tea.Cmd {
	data := make([]help.DescActionPair, 0, len(m.piles))
	for i, p := range m.piles {
		data = append(data, help.DescActionPair{
			Desc: p.ViewName(),
			Action: func() (help.KeyMap, tea.Cmd) {
				m.selectedPile = i
				return nil, nil
			},
		})
	}

	return help.RequestDyanmicKeyMap(data)
}

func (m *model) DeletePile() tea.Cmd {
	data := make([]help.DescActionPair, 0, len(m.piles))
	for i, p := range m.piles {
		if i == m.selectedPile {
			continue
		}
		data = append(data, help.DescActionPair{
			Desc: p.Name,
			Action: func() (help.KeyMap, tea.Cmd) {
				m.piles[i] = m.piles[len(m.piles)-1]
				m.piles = m.piles[:len(m.piles)-1]
				return nil, nil
			},
		})
	}

	return help.RequestDyanmicKeyMap(data)
}

func (m *model) RenamePile() {
	// TODO need another modal model for this.. delay for later
}

func (m *model) MarkPilePersistent() tea.Cmd {
	m.piles[m.selectedPile].Persistent = true

	return nil
}
