package main

import (
	"ishl/internal/help"
	"ishl/internal/modeline"
	"ishl/internal/textinput"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss/v2"
)

// Model represents the state of our TUI application.
type model struct {
	width, height int
	// viewport      viewport.Model
	help         help.HelpModel
	textinput    textinput.Model
	modeline     modeline.Model
	piles        []Pile
	selectedPile int
	selectedPage int
	pageRange    pageRange
}

type pageRange struct {
	firstPage, firstWidth,
	secondPage, secondWidth int
}

func (p *pageRange) addPage(idx int, pages []Page, width int) {
	if p.firstPage <= idx && idx <= p.secondPage {
		// nothing
	} else {
		// always add on the right
		p.secondPage = idx
		p.fitWidthTrimLeft(pages, width)
	}
}

func (p *pageRange) fitWidthTrimLeft(pages []Page, width int) {
	width -= p.secondWidth
	for i := p.secondPage - 1; i > p.secondPage+1; i-- {
		if width+2 > pages[i].output.Width {
			width -= pages[i].output.Width
		} else {
			pages[i].output.Width = width - 2
			p.firstPage = i
			width = 0
			break
		}
	}
	if width > 0 {
		if width+2 < pages[p.firstPage].output.Width {
			pages[p.firstPage].output.Width = width - 2
			p.firstWidth = width - 2
		}
	}
}

func initialModel() model {
	// vp := viewport.New(0, 0)
	// vp.SetContent("CONTENT")

	ti := textinput.New()
	piles := make([]Pile, 0)
	// TODO handle error
	p, _ := NewPile(
		WithPileSetName("default"),
	)
	piles = append(piles, *p)

	return model{
		help: help.NewHelpModel(rootKeyMapFactory),
		// viewport:  vp,
		textinput: ti,
		modeline:  modeline.New(),
		piles:     piles,
	}
}

// Init initializes the application and determines the dark mode setting.
func (m model) Init() tea.Cmd {
	return tea.Batch(tea.EnterAltScreen)
}

// Update handles incoming messages (events) and updates the model state.
func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var (
		vpCmd tea.Cmd
		pCmd  tea.Cmd
		mCmd  tea.Cmd
		oCmd  tea.Cmd
		hCmd  tea.Cmd
	)
	m.help, hCmd = m.help.Update(msg)
	// m.viewport, vpCmd = m.viewport.Update(msg)
	m.textinput, pCmd = m.textinput.Update(msg)
	m.modeline, mCmd = m.modeline.Update(msg)

	pages := &m.piles[m.selectedPile].Pages
	if len(*pages) > 0 {
		currentPage := &(*pages)[m.selectedPage]
		currentPage.output, oCmd = currentPage.output.Update(msg)
	}

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c", "esc":
			return m, tea.Quit
		}

	case pileMsg:
		if msg.cmd == addPile {
			tCmd := m.AddPile()
			return m, tCmd
		}
		if msg.cmd == selectPile {
			tCmd := m.SelectPile()
			return m, tCmd
		}
		if msg.cmd == deletePile {
			tCmd := m.DeletePile()
			return m, tCmd
		}
		if msg.cmd == markPilePersistent {
			tCmd := m.MarkPilePersistent()
			return m, tCmd
		}

	case pageMsg:
		tCmd := m.handlePageCmds(msg)
		return m, tCmd

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

		for i := range m.piles {
			currentPile := &m.piles[i]

			for j := range currentPile.Pages {
				currentPage := &currentPile.Pages[j]
				currentPage.output.Width = (msg.Width/len(currentPile.Pages) - 2)
				currentPage.output.Height = msg.Height - 3
			}
		}
	}

	return m, tea.Batch(vpCmd, pCmd, mCmd, hCmd, oCmd)
}

func (m model) View() string {
	// viewportContent := m.viewport.View()
	textinputView := m.textinput.View()
	helpView := m.help.View()
	modelineView := m.modeline.View()

	// construct the tiling pages layout
	availableWidth := m.width
	viewportContent := lipgloss.NewStyle().Italic(true).Render("< BLANK >")
	viewportContent = lipgloss.Place(m.width, m.height-2, lipgloss.Center, lipgloss.Center, viewportContent)
	if len(m.piles) > 0 && len(m.piles[m.selectedPile].Pages) > 0 {
		pages := make([]string, 0, len(m.piles[m.selectedPile].Pages))
		for i, p := range m.piles[m.selectedPile].Pages {
			if i < m.selectedPage {
				continue
			}
			pageOverflow := availableWidth < p.output.Width+3
			if pageOverflow {
				p.output.Width = availableWidth - 2
			}
			page := p.output.View()
			page = lipgloss.NewStyle().Border(lipgloss.NormalBorder()).Render(page)
			availableWidth -= lipgloss.Width(page)
			pages = append(pages, page)
			if pageOverflow {
				break
			}
		}

		viewportContent = lipgloss.JoinHorizontal(lipgloss.Center, pages...)
	}

	var finalContent string
	if helpView != "" {
		helpWidth := lipgloss.Width(helpView)
		helpHeight := lipgloss.Height(helpView)

		x := max(0, (m.width/2)-(helpWidth/2))
		y := max(0, (m.height/2)-(helpHeight/2))

		canvas := lipgloss.NewCanvas(
			lipgloss.NewLayer(viewportContent).X(0).Y(0),
			lipgloss.NewLayer(textinputView).X(0).Y(0),
			lipgloss.NewLayer(modelineView).X(0).Y(m.height),
			lipgloss.NewLayer(helpView).X(x).Y(y),
		)
		finalContent = lipgloss.NewStyle().Width(m.width).Height(m.height).Render(canvas.Render())
	} else {
		canvas := lipgloss.NewCanvas(
			lipgloss.NewLayer(viewportContent).X(0).Y(0),
			lipgloss.NewLayer(modelineView).X(0).Y(m.height-1),
			lipgloss.NewLayer(textinputView).X(0).Y(0),
		)
		finalContent = lipgloss.NewStyle().Width(m.width).Height(m.height).Render(canvas.Render())
	}

	return finalContent
}

func main() {
	p := tea.NewProgram(initialModel())
	if _, err := p.Run(); err != nil {
		lipgloss.Printf("Could not start program :(\n%v\n", err)
		os.Exit(1)
	}
}
