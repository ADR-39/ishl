package page

import (
	"os/exec"
	"strings"

	"github.com/charmbracelet/bubbles/viewport"
)

type Page struct {
	cmd string
	// Output tea.Model
	Output viewport.Model
	status string // TODO enum probably better
}

type WithPageOption func(*Page)

func NewPage(opts ...WithPageOption) Page {
	var page Page
	for _, opt := range opts {
		opt(&page)
	}

	return page
}

func WithPageSet(cmd string, output viewport.Model) WithPageOption {
	return func(p *Page) {
		p.cmd = cmd
		p.Output = output
	}
}

func WithPageAsPrototype(pg Page) WithPageOption {
	return func(p *Page) {
		*p = pg
	}
}

func WithPageExec(cmd string) WithPageOption {
	return func(p *Page) {
		p.cmd = cmd

		tokens := strings.Split(cmd, " ")
		cmd := exec.Command(tokens[0], tokens[1:]...)
		o, err := cmd.Output()
		if err != nil {
			p.Output.SetContent(err.Error())
		} else {
			p.Output.SetContent(string(o))
		}
	}
}

func WithMockData(cmd string) WithPageOption {
	return func(p *Page) {
		p.cmd = cmd
		p.Output = viewport.New(90, 40)

		tokens := strings.Split(cmd, " ")
		cmd := exec.Command(tokens[0], tokens[1:]...)
		o, err := cmd.Output()
		if err != nil {
			p.Output.SetContent(err.Error())
		} else {
			p.Output.SetContent(string(o))
		}
	}
}

func WithPageSize(width, height int) WithPageOption {
	return func(p *Page) {
		p.Output.Height = height
		p.Output.Width = width
	}
}
