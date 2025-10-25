package ui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type TerminalView struct {
	terminals []Terminal
	activeTab int
	width     int
	height    int
}

type Terminal interface {
	GetID() string
	GetName() string
	GetStatus() string
	GetStatusColor() lipgloss.Color
	View() string
	UpdateViewport(width, height int)
	Start() tea.Cmd
	Stop()
	AddOutput(line string)
}

func NewTerminalView() TerminalView {
	return TerminalView{
		terminals: []Terminal{},
		activeTab: 0,
		width:     0,
		height:    0,
	}
}

func (tv TerminalView) AddTerminal(terminal Terminal) TerminalView {
	tv.terminals = append(tv.terminals, terminal)
	return tv
}

func (tv TerminalView) RemoveTerminal(index int) TerminalView {
	if index >= 0 && index < len(tv.terminals) {
		tv.terminals = append(tv.terminals[:index], tv.terminals[index+1:]...)

		// Ajustar activeTab se necessário
		if tv.activeTab >= len(tv.terminals) {
			tv.activeTab = len(tv.terminals) - 1
		}
		if tv.activeTab < 0 {
			tv.activeTab = 0
		}
	}
	return tv
}

func (tv TerminalView) SetActiveTab(index int) TerminalView {
	if index >= 0 && index < len(tv.terminals) {
		tv.activeTab = index
	}
	return tv
}

func (tv TerminalView) NextTab() TerminalView {
	if len(tv.terminals) > 0 {
		tv.activeTab = (tv.activeTab + 1) % len(tv.terminals)
	}
	return tv
}

func (tv TerminalView) PrevTab() TerminalView {
	if len(tv.terminals) > 0 {
		tv.activeTab = (tv.activeTab - 1 + len(tv.terminals)) % len(tv.terminals)
	}
	return tv
}

func (tv TerminalView) SetSize(width, height int) TerminalView {
	tv.width = width
	tv.height = height

	// Atualizar viewport de todos os terminais
	for _, terminal := range tv.terminals {
		terminal.UpdateViewport(width, height-3) // -3 para header e tabs
	}

	return tv
}

func (tv TerminalView) GetActiveTerminal() Terminal {
	if len(tv.terminals) == 0 || tv.activeTab < 0 || tv.activeTab >= len(tv.terminals) {
		return nil
	}
	return tv.terminals[tv.activeTab]
}

func (tv TerminalView) GetTerminalCount() int {
	return len(tv.terminals)
}

func (tv TerminalView) View() string {
	if len(tv.terminals) == 0 {
		return tv.renderEmptyState()
	}

	// Renderizar tabs
	tabs := tv.renderTabs()

	// Renderizar terminal ativo
	activeTerminal := tv.GetActiveTerminal()
	if activeTerminal == nil {
		return tv.renderEmptyState()
	}

	terminalContent := activeTerminal.View()

	return fmt.Sprintf("%s\n%s", tabs, terminalContent)
}

func (tv TerminalView) renderTabs() string {
	if len(tv.terminals) == 0 {
		return ""
	}

	var tabs []string
	for i, terminal := range tv.terminals {
		tabStyle := lipgloss.NewStyle().
			Padding(0, 1).
			MarginRight(1)

		if i == tv.activeTab {
			tabStyle = tabStyle.
				Background(lipgloss.Color("7")).
				Foreground(lipgloss.Color("0")).
				Bold(true)
		} else {
			tabStyle = tabStyle.
				Background(lipgloss.Color("8")).
				Foreground(lipgloss.Color("15"))
		}

		statusColor := terminal.GetStatusColor()
		statusStyle := lipgloss.NewStyle().Foreground(statusColor)
		status := statusStyle.Render(terminal.GetStatus())

		tabText := fmt.Sprintf("%d: %s [%s]", i+1, terminal.GetName(), status)
		tabs = append(tabs, tabStyle.Render(tabText))
	}

	return strings.Join(tabs, "")
}

func (tv TerminalView) renderEmptyState() string {
	emptyStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("8")).
		Italic(true).
		Align(lipgloss.Center)

	return emptyStyle.Render("Nenhum terminal ativo. Pressione Enter em um script para executar.")
}

func (tv TerminalView) GetTerminalByID(id string) Terminal {
	for _, terminal := range tv.terminals {
		if terminal.GetID() == id {
			return terminal
		}
	}
	return nil
}

func (tv TerminalView) GetTerminalIndexByID(id string) int {
	for i, terminal := range tv.terminals {
		if terminal.GetID() == id {
			return i
		}
	}
	return -1
}
