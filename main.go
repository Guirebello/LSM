package main

import (
	"log"

	"github.com/Guirebello/LSM/internal/ui"
	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	// Inicializar o modelo
	model, err := ui.InitialModel()
	if err != nil {
		log.Fatal("Erro ao inicializar modelo:", err)
	}

	// Criar e executar o programa
	p := tea.NewProgram(model, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		log.Fatal("Erro ao executar programa:", err)
	}
}
