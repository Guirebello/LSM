package main

import (
	// "fmt"
	"log"
	"os"
	// "github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

// Stuff bellow is required by bubbleTea
// Based in the elm architecture model

type model struct{}

func initialModel() model {
	return model{}
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if val, ok := msg.(tea.KeyMsg); ok {
		key := val.String()
		os.WriteFile()
		// return m, tea.Quit
	}

	return m, nil
}

func (m model) View() string {
	return "Meus parabens"
}

func main() {
	p := tea.NewProgram(initialModel())
	if _, err := p.Run(); err != nil {
		log.Fatal(err)
	}
}
