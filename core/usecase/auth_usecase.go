package usecase

import (
	"fmt"
	"strings"
	"tui/core/domain/input"

	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/lipgloss"
)

func LoginInput() input.Model {
	inputs := make([]textinput.Model, 2)
	inputs[0] = NewInput(input.InputData{
		Placeholder: "Username",
		CharLimit:   40,
		Width:       40,
		Focus:       true,
	})
	inputs[1] = NewInput(input.InputData{
		Placeholder: "Senha",
		CharLimit:   40,
		Width:       40,
		Password:    true,
		Character:   '•',
		Blur:        true,
	})

	return input.Model{
		Input:      inputs,
		Focused:    0,
		Quitting:   false,
		TotalItems: len(inputs) + 2,
	}
}
func Buttons(m *input.Model) (string, string) {

	base := lipgloss.NewStyle().
		Padding(0, 2).
		Border(lipgloss.RoundedBorder())

	loginStyle := base
	registerStyle := base

	loginIndex := len(m.Input)
	registerIndex := len(m.Input) + 1

	if m.Focused == loginIndex {
		loginStyle = loginStyle.
			Background(lipgloss.Color("205")).
			Foreground(lipgloss.Color("0"))
	} else {
		loginStyle = loginStyle.
			BorderForeground(lipgloss.Color("240"))
	}

	if m.Focused == registerIndex {
		registerStyle = registerStyle.
			Background(lipgloss.Color("205")).
			Foreground(lipgloss.Color("0"))
	} else {
		registerStyle = registerStyle.
			BorderForeground(lipgloss.Color("240"))
	}

	loginButton := loginStyle.Render("Login")
	registerButton := registerStyle.Render("Registrar")

	return loginButton, registerButton
}

func CallBackButtons(m *input.Model) {
	loginIndex := len(m.Input)
	registerIndex := len(m.Input) + 1

	switch m.Focused {
	case loginIndex:
		fmt.Println("Login selecionado")
	case registerIndex:
		fmt.Println("Registrar selecionado")
	}
}

func AuthLoginHandler(m *input.Model) {
	if m.Quitting {
		m.Card = "Saindo...\n"
		return
	}

	title := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("205")).
		Align(lipgloss.Center).
		Width(40).
		MarginBottom(1).
		Render("Login")

	var inputsBuilder strings.Builder

	for i := range m.Input {

		style := lipgloss.NewStyle().
			Border(lipgloss.NormalBorder()).
			Padding(0, 1)

		if i == m.Focused {
			style = style.BorderForeground(lipgloss.Color("205"))
		} else {
			style = style.BorderForeground(lipgloss.Color("240"))
		}

		inputsBuilder.WriteString(
			style.Render(m.Input[i].View()),
		)
		inputsBuilder.WriteString("\n")
	}

	footer := lipgloss.NewStyle().
		Foreground(lipgloss.Color("240")).
		MarginTop(1).
		Render("TAB → próximo  |  ENTER → confirmar")
	buttonL, buttonR := Buttons(m)
	buttonsRow := lipgloss.JoinHorizontal(
		lipgloss.Center,
		buttonL,
		"   ",
		buttonR,
	)
	content := lipgloss.JoinVertical(
		lipgloss.Left,
		title,
		inputsBuilder.String(),
		footer,
		buttonsRow,
	)

	card := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("62")).
		Padding(1, 3).
		Render(content)

	m.Card = lipgloss.Place(
		m.Width,
		m.Height,
		lipgloss.Center,
		lipgloss.Center,
		card,
	)
}
