package terminal

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"sync"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type Terminal struct {
	ID       string
	Name     string
	Script   string
	Output   []string
	Viewport viewport.Model
	Running  bool
	ExitCode int
	Error    error
	mu       sync.RWMutex
	cmd      *exec.Cmd
	ctx      context.Context
	cancel   context.CancelFunc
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

// Canal para enviar output em tempo real
var outputChan = make(chan OutputMsg, 100)

// GetOutputChannel retorna o canal de output
func GetOutputChannel() <-chan OutputMsg {
	return outputChan
}

func NewTerminal(id, name, script string) *Terminal {
	vp := viewport.New(0, 0)

	return &Terminal{
		ID:       id,
		Name:     name,
		Script:   script,
		Output:   []string{},
		Viewport: vp,
		Running:  false,
		ExitCode: -1,
	}
}

func (t *Terminal) Start() tea.Cmd {
	if t.Running {
		return nil
	}

	t.ctx, t.cancel = context.WithCancel(context.Background())

	// Tornar o script executável
	os.Chmod(t.Script, 0755)

	t.cmd = exec.CommandContext(t.ctx, "bash", t.Script)
	t.Running = true

	return func() tea.Msg {
		// Capturar stdout
		stdout, err := t.cmd.StdoutPipe()
		if err != nil {
			return TerminalExitMsg{TerminalID: t.ID, ExitCode: -1, Error: err}
		}

		// Capturar stderr
		stderr, err := t.cmd.StderrPipe()
		if err != nil {
			return TerminalExitMsg{TerminalID: t.ID, ExitCode: -1, Error: err}
		}

		// Iniciar o comando
		if err := t.cmd.Start(); err != nil {
			return TerminalExitMsg{TerminalID: t.ID, ExitCode: -1, Error: err}
		}

		// Ler stdout em goroutine
		go func() {
			scanner := bufio.NewScanner(stdout)
			for scanner.Scan() {
				line := scanner.Text()
				// Enviar output via canal
				select {
				case outputChan <- OutputMsg{TerminalID: t.ID, Line: line}:
				default:
					// Canal cheio, ignorar
				}
			}
		}()

		// Ler stderr em goroutine
		go func() {
			scanner := bufio.NewScanner(stderr)
			for scanner.Scan() {
				line := scanner.Text()
				// Enviar erro via canal
				select {
				case outputChan <- OutputMsg{TerminalID: t.ID, Line: "ERROR: " + line}:
				default:
					// Canal cheio, ignorar
				}
			}
		}()

		// Aguardar o comando terminar
		err = t.cmd.Wait()
		t.Running = false

		exitCode := 0
		if err != nil {
			if exitError, ok := err.(*exec.ExitError); ok {
				exitCode = exitError.ExitCode()
			} else {
				exitCode = -1
			}
		}

		return TerminalExitMsg{TerminalID: t.ID, ExitCode: exitCode, Error: err}
	}
}

func (t *Terminal) Stop() {
	if t.Running && t.cancel != nil {
		t.cancel()
		t.Running = false
	}
}

func (t *Terminal) AddOutput(line string) {
	t.mu.Lock()
	defer t.mu.Unlock()

	t.Output = append(t.Output, line)

	// Atualizar viewport
	content := strings.Join(t.Output, "\n")
	t.Viewport.SetContent(content)

	// Scroll para o final
	if len(t.Output) > 0 {
		t.Viewport.GotoBottom()
	}
}

func (t *Terminal) GetID() string {
	return t.ID
}

func (t *Terminal) GetName() string {
	return t.Name
}

func (t *Terminal) GetStatus() string {
	if t.Running {
		return "Running"
	}
	if t.ExitCode == 0 {
		return "Completed"
	}
	if t.ExitCode > 0 {
		return fmt.Sprintf("Error (%d)", t.ExitCode)
	}
	return "Stopped"
}

func (t *Terminal) GetStatusColor() lipgloss.Color {
	if t.Running {
		return lipgloss.Color("2") // Verde
	}
	if t.ExitCode == 0 {
		return lipgloss.Color("2") // Verde
	}
	return lipgloss.Color("1") // Vermelho
}

func (t *Terminal) UpdateViewport(width, height int) {
	t.Viewport.Width = width
	t.Viewport.Height = height

	// Reconstruir conteúdo
	content := strings.Join(t.Output, "\n")
	t.Viewport.SetContent(content)
}

func (t *Terminal) View() string {
	status := t.GetStatus()
	statusColor := t.GetStatusColor()

	header := lipgloss.NewStyle().
		Foreground(lipgloss.Color("15")).
		Bold(true).
		Render(fmt.Sprintf("Terminal: %s [%s]", t.Name, status))

	// Adicionar cor ao status
	statusStyle := lipgloss.NewStyle().Foreground(statusColor)
	coloredStatus := statusStyle.Render(status)
	header = strings.Replace(header, status, coloredStatus, 1)

	// Se não há output, mostrar mensagem
	if len(t.Output) == 0 {
		emptyMsg := lipgloss.NewStyle().
			Foreground(lipgloss.Color("8")).
			Italic(true).
			Render("Nenhum output ainda...")
		return fmt.Sprintf("%s\n\n%s", header, emptyMsg)
	}

	// Mostrar output
	output := t.Viewport.View()
	return fmt.Sprintf("%s\n\n%s", header, output)
}
