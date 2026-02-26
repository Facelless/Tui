package main

import (
	"fmt"
	"os"
	"tui/core/domain/input"
	"tui/core/usecase"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

type model struct {
	modelLoc input.Model
}

func (m model) Init() tea.Cmd {
	return textinput.Blink
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.KeyMsg:
		switch msg.String() {
		case "tab":
			if m.modelLoc.Focused < len(m.modelLoc.Input) {
				m.modelLoc.Input[m.modelLoc.Focused].Blur()
			}

			m.modelLoc.Focused = (m.modelLoc.Focused + 1) % m.modelLoc.TotalItems

			if m.modelLoc.Focused < len(m.modelLoc.Input) {
				m.modelLoc.Input[m.modelLoc.Focused].Focus()
			}
		case "enter":
			usecase.CallBackButtons(&m.modelLoc)
			return m, tea.Quit

		case "esc", "ctrl+c":
			m.modelLoc.Quitting = true
			return m, tea.Quit
		}

	case tea.WindowSizeMsg:
		m.modelLoc.Width = msg.Width
		m.modelLoc.Height = msg.Height
		return m, nil
	}

	var cmds []tea.Cmd

	for i := range m.modelLoc.Input {
		var cmd tea.Cmd
		m.modelLoc.Input[i], cmd = m.modelLoc.Input[i].Update(msg)
		cmds = append(cmds, cmd)
	}
	usecase.Render(&m.modelLoc)
	return m, tea.Batch(cmds...)
}

func (m model) View() string {
	return m.modelLoc.Card
}

func main() {
	p := tea.NewProgram(model{
		modelLoc: usecase.NewModel(),
	})
	if err := p.Start(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
