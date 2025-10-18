package page

import (
	"os/exec"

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

func WithPageExec(cmd string) WithPageOption {
	return func(p *Page) {
		p.cmd = cmd
		// TODO
		// p.output = cmd + " running.."
	}
}

func WithMockData(cmd string) WithPageOption {
	return func(p *Page) {
		p.cmd = cmd
		p.Output = viewport.New(90, 40)

		cmd := exec.Command("man", "ls")
		o, err := cmd.Output()
		if err != nil {
			p.Output.SetContent(err.Error())
		} else {
			p.Output.SetContent(string(o))
		}
	}
}
