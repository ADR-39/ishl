package main

import (
	"errors"
	"fmt"

	"github.com/charmbracelet/lipgloss"
	random_project_generator "github.com/kevinburke/go-random-project-generator"
)

const (
	borderLen = 2
)

var (
	ErrInvalidPileState = errors.New("invalid pile state")
	pageStyle           = lipgloss.NewStyle().Border(lipgloss.NormalBorder())
	selectedPageStyle   = pageStyle.BorderForeground(lipgloss.AdaptiveColor{Light: "#000000", Dark: "#ecbe7b"})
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
	Pages        []Page
	Name         string
	Persistent   bool
	pageRange    pageRange
	selectedPage int
}

// pageRange represents inclusive page range
type pageRange struct {
	beginPage, beginWidth,
	endPage, endWidth int
}

// func (pr *pageRange) computeRange(pl *Pile) {
// 	switch {
// 	case pl.selectedPage < pr.beginPage && pl.selectedPage < pr.endPage:
// 		// NOTHING
// 	case pl.selectedPage == pr.beginPage:
// 		widthDiff := pl.CurrentPage().output.Width - pr.beginWidth
// 		pr.beginWidth += widthDiff
// 		pr.endWidth -= widthDiff
// 	case pl.selectedPage == pr.endPage:
// 		widthDiff := pl.CurrentPage().output.Width - pr.endWidth
// 		pr.beginWidth -= widthDiff
// 		pr.endWidth += widthDiff
// 	case pl.selectedPage < pr.beginPage:
// 		// similar to the following
// 	case pl.selectedPage > pr.endPage:
// 		pr.endPage = pl.selectedPage
// 		pr.endWidth = pl.Pages[pr.endPage].output.Width

// 		currentWidth := pr.endWidth

// 		// Iterate backward from the page *before* the selected one.
// 		for i := pl.selectedPage - 1; i >= 0; i-- {
// 			pageWidth := pl.Pages[i].output.Width

// 			if currentWidth+pageWidth <= termWidth {
// 				// Room for the full page.
// 				currentWidth += pageWidth
// 				pr.beginPage = i
// 				pr.beginWidth = pageWidth // Full width
// 			} else if currentWidth < termWidth {
// 				// Only room for a partial page. This is the new beginPage.
// 				pr.beginPage = i
// 				pr.beginWidth = termWidth - currentWidth // Partial width
// 				break                                    // Stop packing
// 			} else {
// 				// No room left, the previous page was the beginPage.
// 				break
// 			}
// 		}
// 	}

// }

type WithPileOption func(*Pile)

func (pr *pageRange) consumedWidth(pl *Pile) int {
	if pr.beginPage == pr.endPage {
		return pr.beginWidth + borderLen
	}

	width := pr.beginWidth + borderLen
	for i := pr.beginPage + 1; i < pr.endPage; i++ {
		width += pl.Pages[i].output.Width + borderLen
	}
	width += pr.endWidth + borderLen

	return width
}

func (pr *pageRange) addPage(pl *Pile, idx, width int) {
	if pr.beginWidth == 0 { // if first page
		pr.beginWidth = pl.CurrentPage().output.Width
		pr.endWidth = pl.CurrentPage().output.Width
		return
	}

	if idx > pr.endPage {
		// TODO loop until no more width
		freeWidth := width - pr.consumedWidth(pl)
		if freeWidth >= pl.Pages[idx].output.Width {
			pr.endPage++
			pr.endWidth = pl.Pages[idx].output.Width
		} else if freeWidth > borderLen {
			pr.endPage++
			pr.endWidth = max(freeWidth-borderLen, 0)
		}
	}
	// TODO other cases, page not added at the end.. added next?
}

func (p *pageRange) deletePage(idx int) {
	// REVIEW stub function
}

func (pr *pageRange) selectPage(pl *Pile) {
	// if selectedPage in range, do nothing
	// if selectedPage is boundary, show it fully and trim from the other side as much as needed
	// if selectedPage just near a boundary, similar to the previous one!
	// else, do not know yet..
	switch {
	case pr.beginPage < pl.selectedPage && pl.selectedPage < pr.endPage:
		// nothing
	case pr.endPage == pl.selectedPage:
		widthDiff := pl.Pages[pl.selectedPage].output.Width - pr.endWidth
		pr.endWidth = pl.Pages[pl.selectedPage].output.Width
		pr.beginWidth -= widthDiff
	case pr.beginPage == pl.selectedPage:
		widthDiff := pl.Pages[pl.selectedPage].output.Width - pr.beginWidth
		pr.beginWidth = pl.Pages[pl.selectedPage].output.Width
		pr.endWidth -= widthDiff
	case pr.endPage+1 == pl.selectedPage:
		pr.endPage += 1
		pr.endWidth = pl.Pages[pl.selectedPage].output.Width
		freeWidth := 0
		for {
			if pr.endWidth <= pr.beginWidth+freeWidth {
				pr.beginWidth = (pr.beginWidth + freeWidth) - (pr.endWidth)
				break
			}

			freeWidth += pr.beginWidth
			pr.beginPage++
			pr.beginWidth = pl.Pages[pr.beginPage].output.Width

			if pr.beginPage == pr.endPage {
				break
			}
		}
	case pr.beginPage-1 == pl.selectedPage:
		pr.beginPage -= 1
		pr.beginWidth = pl.Pages[pl.selectedPage].output.Width
		freeWidth := 0
		for {
			if pr.beginWidth <= pr.endWidth+freeWidth {
				pr.endWidth = (pr.endWidth + freeWidth) - (pr.beginWidth)
				break
			}

			freeWidth += pr.endWidth
			pr.endPage--
			pr.endWidth = pl.Pages[pr.endPage].output.Width

			if pr.beginPage == pr.endPage {
				break
			}
		}
	}
}

func (pl Pile) View() string {
	if len(pl.Pages) == 0 { // if empty, return empty string
		return ""
	}

	pages := make([]string, 0, len(pl.Pages))

	// begin page
	p := pl.Pages[pl.pageRange.beginPage]
	p.output.Width = pl.pageRange.beginWidth
	page := p.output.View()
	page = getPageStyle(pl.pageRange.beginPage == pl.selectedPage).Render(page)
	pages = append(pages, page)

	// inner pages
	for i := pl.pageRange.beginPage + 1; i < pl.pageRange.endPage; i++ {
		p := pl.Pages[i]
		page := p.output.View()
		page = getPageStyle(i == pl.selectedPage).Render(page)
		pages = append(pages, page)
	}

	// end page
	if pl.pageRange.beginPage != pl.pageRange.endPage {
		p = pl.Pages[pl.pageRange.endPage]
		p.output.Width = pl.pageRange.endWidth
		page = p.output.View()
		page = getPageStyle(pl.pageRange.endPage == pl.selectedPage).Render(page)
		pages = append(pages, page)
	}

	return lipgloss.JoinHorizontal(lipgloss.Center, pages...)
}

// CurrentPage returns a reference to the select page in the pile
func (pl *Pile) CurrentPage() *Page {
	return &pl.Pages[pl.selectedPage]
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
