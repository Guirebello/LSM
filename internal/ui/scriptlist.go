package ui

import (
	"path/filepath"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type ScriptItem struct {
	Path string
	Name string
}

func (s ScriptItem) Title() string {
	return s.Name
}

func (s ScriptItem) Description() string {
	return s.Path
}

func (s ScriptItem) FilterValue() string {
	return s.Name
}

type ScriptList struct {
	list list.Model
}

func NewScriptList(scripts []string) ScriptList {
	items := make([]list.Item, len(scripts))
	for i, script := range scripts {
		name := filepath.Base(script)
		items[i] = ScriptItem{
			Path: script,
			Name: name,
		}
	}

	l := list.New(items, list.NewDefaultDelegate(), 0, 0)
	l.Title = "Scripts"
	l.SetShowStatusBar(false)
	l.SetFilteringEnabled(true)
	l.Styles.Title = lipgloss.NewStyle().
		Foreground(lipgloss.Color("15")).
		Bold(true)

	return ScriptList{list: l}
}

func (sl ScriptList) Update(msg tea.Msg) (ScriptList, tea.Cmd) {
	var cmd tea.Cmd
	sl.list, cmd = sl.list.Update(msg)
	return sl, cmd
}

func (sl ScriptList) View() string {
	return sl.list.View()
}

func (sl ScriptList) SelectedScript() string {
	if item, ok := sl.list.SelectedItem().(ScriptItem); ok {
		return item.Path
	}
	return ""
}

func (sl ScriptList) SetSize(width, height int) ScriptList {
	sl.list.SetWidth(width)
	sl.list.SetHeight(height)
	return sl
}

func (sl ScriptList) SetFilteringEnabled(enabled bool) ScriptList {
	sl.list.SetFilteringEnabled(enabled)
	return sl
}

func (sl ScriptList) FilterValue() string {
	return sl.list.FilterValue()
}

func (sl ScriptList) SetShowStatusBar(show bool) ScriptList {
	sl.list.SetShowStatusBar(show)
	return sl
}
