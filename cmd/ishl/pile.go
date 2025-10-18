package main

import (
	"errors"
	"fmt"
	"math"
	"slices"

	"github.com/charmbracelet/lipgloss"
	random_project_generator "github.com/kevinburke/go-random-project-generator"
)

const (
	borderLen = 2
)

var (
	ErrInvalidPileState = errors.New("invalid pile state")
	pageStyle           = lipgloss.NewStyle().Border(lipgloss.NormalBorder())
	selectedPageStyle   = pageStyle.BorderForeground(lipgloss.AdaptiveColor{Light: "#000000", Dark: "#0aa43e"})
)

func getPageStyle(isSelected bool) lipgloss.Style {
	if isSelected {
		return selectedPageStyle
	} else {
		return pageStyle
	}
}

// Pile represents a pile of pages
type Pile struct {
	FrameWidth int
	Pages      []Page
	Name       string
	Persistent bool
	offset     struct {
		page  int
		width int
	}
	selectedPage int
}

type WithPileOption func(*Pile)

// CurrentPage returns a reference to the select page in the pile
func (pl *Pile) CurrentPage() *Page {
	return &pl.Pages[pl.selectedPage]
}

func (m *model) CurrentPile() *Pile {
	return &m.piles[m.selectedPile]
}

// ViewName returns the presentation string for the page name
func (pl Pile) ViewName() string {
	if pl.Persistent {
		return pl.Name
	}
	return fmt.Sprintf("*%s*", pl.Name)
}

func WithPileSetName(name string) WithPileOption {
	return func(p *Pile) {
		p.Name = name
	}
}

func WithPileRandomName() WithPileOption {
	return func(p *Pile) {
		p.Name = random_project_generator.Generate()
	}
}

func WithPilePersistent() WithPileOption {
	return func(p *Pile) {
		p.Persistent = true
	}
}

func NewPile(opts ...WithPileOption) (*Pile, error) {
	p := Pile{Pages: make([]Page, 0)}
	// p.Pages = append(p.Pages, newPage(withMockData("man man")))

	for _, opt := range opts {
		opt(&p)
	}

	err := p.validate()
	if err != nil {
		return nil, err
	}

	return &p, nil
}

// TODO
func (pl Pile) validate() error {
	// return ErrInvalidPileState
	return nil
}

///////////////////////////////////////////////////////////////////////////////
//                              Pages Management                             //
///////////////////////////////////////////////////////////////////////////////

// selectNextPage selects the page next to the selected one
func (pl *Pile) selectNextPage() {
	pl.selectedPage++
	width := pl.offset.width

	for _, pg := range pl.Pages[pl.offset.page+1 : pl.selectedPage+1] {
		width += pg.output.Width
	}

	offsetWidth := width - pl.FrameWidth
	if offsetWidth > 0 {
		pl.scrollHorizontal(offsetWidth)
	}
}

// selectPrevPage selects the page previous to the selected one
func (pl *Pile) selectPrevPage() {
	pl.selectedPage--
	pl.offset.page = pl.selectedPage
	pl.offset.width = pl.Pages[pl.selectedPage].output.Width
}

func (pl *Pile) View() string {
	if len(pl.Pages) == 0 {
		return ""
	}

	firstPg := pl.Pages[pl.offset.page]
	firstPg.output.Width = pl.offset.width
	width := pl.offset.width + borderLen

	pagesV := make([]string, 0)
	v := getPageStyle(pl.offset.page == pl.selectedPage).Render(firstPg.output.View())
	pagesV = append(pagesV, v)

	var diff int
	for i, pg := range pl.Pages[pl.offset.page+1:] {
		diff = pl.FrameWidth - (width + pg.output.Width + borderLen)
		i += pl.offset.page + 1
		if diff <= 0 {
			pg.output.Width += diff
			v = getPageStyle(i == pl.selectedPage).Render(pg.output.View())
			pagesV = append(pagesV, v)
			break
		}

		v = getPageStyle(i == pl.selectedPage).Render(pg.output.View())
		pagesV = append(pagesV, v)
		width += pg.output.Width + borderLen
	}

	// return strconv.Itoa(-diff)
	return lipgloss.JoinHorizontal(lipgloss.Top, pagesV...)
}

func (pl *Pile) deletePage() {
	pl.Pages = slices.Delete(pl.Pages, pl.selectedPage, pl.selectedPage+1)
	if len(pl.Pages) == 0 {
		return
	}
	if pl.selectedPage == len(pl.Pages) {
		if pl.selectedPage == pl.offset.page {
			pl.offset.page--
		}

		pl.selectedPage--
	}
	if pl.selectedPage == pl.offset.page {
		pl.offset.width = pl.Pages[pl.selectedPage].output.Width
	}
}

func (pl *Pile) addPage() {
	p := newPage(withMockData("man man"))
	if len(pl.Pages) == 0 {
		pl.Pages = slices.Insert(pl.Pages, pl.selectedPage, p)
		pl.offset.width = p.output.Width
		return
	}
	pl.Pages = slices.Insert(pl.Pages, pl.selectedPage+1, p)
}

func (pl *Pile) scrollHorizontal(offset int) {
	offsetAbs := int(math.Abs(float64(offset)))
	sign := 1
	if offset < 0 {
		sign *= -1
	}

	for offsetAbs > 0 {
		// BUG if 2 pages, then moved to the second, offsetWidthDiff is 0 and next page will show solely!
		offsetWidthDiff := pl.Pages[pl.offset.page].output.Width - pl.offset.width
		if offsetWidthDiff > 0 {
			w := min(offsetAbs, offsetWidthDiff)
			pl.offset.width += w
			offsetAbs -= w
		} else {
			pl.offset.page += sign
			pl.offset.width = pl.Pages[pl.offset.page].output.Width
			offsetAbs = 0
		}
	}
}

func (pl *Pile) resizePage(n int) {
	if len(pl.Pages) == 0 {
		return
	}

	pl.CurrentPage().output.Width += n
	if pl.selectedPage == pl.offset.page {
		pl.offset.width += n
	}
}

func (pl *Pile) centerPage() {
	// TODO
}
