package main

import (
	"os/exec"

	"github.com/charmbracelet/bubbles/viewport"
)

type Page struct {
	cmd string
	// output tea.Model
	output viewport.Model
	status string // TODO enum probably better
}

type WithPageOption func(*Page)

func newPage(opts ...WithPageOption) Page {
	var page Page
	for _, opt := range opts {
		opt(&page)
	}

	return page
}

func withPageSet(cmd string, output viewport.Model) WithPageOption {
	return func(p *Page) {
		p.cmd = cmd
		p.output = output
	}
}

func withPageExec(cmd string) WithPageOption {
	return func(p *Page) {
		p.cmd = cmd
		// TODO
		// p.output = cmd + " running.."
	}
}

func withMockData(cmd string) WithPageOption {
	return func(p *Page) {
		p.cmd = cmd
		p.output = viewport.New(90, 40)

		cmd := exec.Command("man", "ls")
		o, err := cmd.Output()
		if err != nil {
			p.output.SetContent(err.Error())
		} else {
			p.output.SetContent(string(o))
		}
	}
}
