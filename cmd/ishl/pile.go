package main

import (
	"errors"
	"fmt"

	random_project_generator "github.com/kevinburke/go-random-project-generator"
)

var (
	ErrInvalidPileState = errors.New("invalid pile state")
)

// Pile represents a pile of pages
type Pile struct {
	Pages      []Page
	Name       string
	Persistent bool
}

type WithPileOption func(*Pile)

func (p Pile) ViewName() string {
	if p.Persistent {
		return p.Name
	}
	return fmt.Sprintf("*%s*", p.Name)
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
func (p Pile) validate() error {
	// return ErrInvalidPileState
	return nil
}
