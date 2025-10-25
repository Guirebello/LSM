package ui

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/Guirebello/LSM/internal/config"
	"github.com/Guirebello/LSM/internal/terminal"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type model struct {
	config       *config.Config
	scriptList   ScriptList
	terminalView TerminalView
	width        int
	height       int
	quitting     bool
}

type OutputMsg struct {
	TerminalID string
	Line       string
}

type TerminalExitMsg struct {
	TerminalID string
	ExitCode   int
	Error      error
}

func InitialModel() (model, error) {
	cfg := config.New()

	// Garantir que o diretório de scripts existe
	if err := cfg.EnsureScriptsDir(); err != nil {
		return model{}, err
	}

	// Carregar scripts
	scripts, err := cfg.GetScriptFiles()
	if err != nil {
		return model{}, err
	}

	scriptList := NewScriptList(scripts)
	terminalView := NewTerminalView()

	return model{
		config:       cfg,
		scriptList:   scriptList,
		terminalView: terminalView,
		width:        0,
		height:       0,
		quitting:     false,
	}, nil
}

func (m model) Init() tea.Cmd {
	// Iniciar ticker para processar output em tempo real
	return tea.Batch(
		m.tick(),
	)
}

func (m model) tick() tea.Cmd {
	return tea.Tick(time.Millisecond*100, func(t time.Time) tea.Msg {
		// Verificar se há output no canal
		select {
		case output := <-terminal.GetOutputChannel():
			return output
		default:
			return nil
		}
	})
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

		// Atualizar tamanhos dos componentes
		leftWidth := m.width / 3
		rightWidth := m.width - leftWidth - 1

		m.scriptList = m.scriptList.SetSize(leftWidth, m.height-2)
		m.terminalView = m.terminalView.SetSize(rightWidth, m.height-2)

	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			m.quitting = true
			return m, tea.Quit

		case "enter":
			// Executar script selecionado
			scriptPath := m.scriptList.SelectedScript()
			if scriptPath != "" {
				return m.executeScript(scriptPath)
			}

		case "tab":
			// Próxima aba
			m.terminalView = m.terminalView.NextTab()

		case "shift+tab":
			// Aba anterior
			m.terminalView = m.terminalView.PrevTab()

		case "ctrl+w":
			// Fechar aba atual
			if m.terminalView.GetTerminalCount() > 0 {
				m.terminalView = m.terminalView.RemoveTerminal(m.terminalView.activeTab)
			}

		case "ctrl+r":
			// Reiniciar terminal atual
			return m.restartCurrentTerminal()

		case "ctrl+x":
			// Parar terminal atual
			return m.stopCurrentTerminal()

		default:
			// Passar para a lista de scripts
			m.scriptList, cmd = m.scriptList.Update(msg)
		}

	case OutputMsg:
		// Adicionar output ao terminal correspondente
		if terminal := m.terminalView.GetTerminalByID(msg.TerminalID); terminal != nil {
			terminal.AddOutput(msg.Line)
		}
		// Continuar o ticker
		return m, m.tick()

	case TerminalExitMsg:
		// Terminal terminou de executar
		if terminal := m.terminalView.GetTerminalByID(msg.TerminalID); terminal != nil {
			// Atualizar status do terminal
		}
	}

	// Continuar o ticker se não há comando específico
	if cmd == nil {
		cmd = m.tick()
	}

	return m, cmd
}

func (m model) View() string {
	if m.quitting {
		return "Saindo...\n"
	}

	// Layout dividido
	leftWidth := m.width / 3
	rightWidth := m.width - leftWidth - 1

	// Renderizar lista de scripts
	scriptView := m.scriptList.View()

	// Renderizar área de terminais
	terminalView := m.terminalView.View()

	// Criar layout dividido
	leftPanel := lipgloss.NewStyle().
		Width(leftWidth).
		Height(m.height - 2).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("8")).
		Render(scriptView)

	rightPanel := lipgloss.NewStyle().
		Width(rightWidth).
		Height(m.height - 2).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("8")).
		Render(terminalView)

	// Layout horizontal
	layout := lipgloss.JoinHorizontal(lipgloss.Left, leftPanel, rightPanel)

	// Adicionar controles na parte inferior
	controls := m.renderControls()

	return fmt.Sprintf("%s\n%s", layout, controls)
}

func (m model) executeScript(scriptPath string) (tea.Model, tea.Cmd) {
	// Criar novo terminal
	scriptName := filepath.Base(scriptPath)
	terminalID := fmt.Sprintf("terminal_%d", time.Now().UnixNano())

	newTerminal := terminal.NewTerminal(terminalID, scriptName, scriptPath)

	// Adicionar ao terminal view
	m.terminalView = m.terminalView.AddTerminal(newTerminal)

	// Iniciar o terminal
	cmd := newTerminal.Start()

	return m, cmd
}

func (m model) restartCurrentTerminal() (tea.Model, tea.Cmd) {
	activeTerminal := m.terminalView.GetActiveTerminal()
	if activeTerminal == nil {
		return m, nil
	}

	// Parar terminal atual
	activeTerminal.Stop()

	// Reiniciar
	cmd := activeTerminal.Start()

	return m, cmd
}

func (m model) stopCurrentTerminal() (tea.Model, tea.Cmd) {
	activeTerminal := m.terminalView.GetActiveTerminal()
	if activeTerminal == nil {
		return m, nil
	}

	activeTerminal.Stop()

	return m, nil
}

func (m model) renderControls() string {
	controls := []string{
		"q: sair",
		"Enter: executar",
		"Tab: próxima aba",
		"Ctrl+W: fechar aba",
		"Ctrl+R: reiniciar",
		"Ctrl+C: parar",
	}

	controlStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("8")).
		Align(lipgloss.Center)

	return controlStyle.Render(strings.Join(controls, " | "))
}
