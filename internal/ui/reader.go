package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var titleStyle = lipgloss.NewStyle().
	Foreground(lipgloss.Color("#04B575")).
	Bold(true).
	MarginLeft(2)

type Model struct {
	content  string
	title    string
	viewport viewport.Model
	ready    bool
}

func NewModel(title, content string) Model {
	return Model{
		title:   title,
		content: content,
	}
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var (
		cmd  tea.Cmd
		cmds []tea.Cmd
	)

	switch msg := msg.(type) {
	case tea.KeyMsg:
		if k := msg.String(); k == "q" || k == "ctrl+c" || k == "esc" {
			return m, tea.Quit
		}

	case tea.WindowSizeMsg:
		headerHeight := 3
		footerHeight := 2
		verticalMarginHeight := headerHeight + footerHeight

		if !m.ready {
			m.viewport = viewport.New(msg.Width, msg.Height-verticalMarginHeight)
			m.viewport.YPosition = headerHeight
			m.viewport.SetContent(m.content)
			m.ready = true
		} else {
			m.viewport.Width = msg.Width
			m.viewport.Height = msg.Height - verticalMarginHeight
		}
	}

	m.viewport, cmd = m.viewport.Update(msg)
	cmds = append(cmds, cmd)

	return m, tea.Batch(cmds...)
}

func (m Model) View() string {
	if !m.ready {
		return "\n  Initializing..."
	}

	header := titleStyle.Render(fmt.Sprintf("📖 Reading: %s", m.title))
	line := strings.Repeat("─", m.viewport.Width)

	wrappedContent := lipgloss.NewStyle().
				Width(m.viewport.Width - 4). // Leave a little margin
				PaddingLeft(2).
				Render(m.content)

	m.viewport.SetContent(wrappedContent)
		
	return fmt.Sprintf("%s\n%s\n%s\n%s", 
		header, 
		line, 
		m.viewport.View(), 
		"  (q to quit | j/k to scroll)")
}
