package usecase

import (
	"tui/core/domain/input"

	"github.com/charmbracelet/bubbles/textinput"
)

func NewInput(data input.InputData) textinput.Model {
	ti := textinput.New()

	ti.Placeholder = data.Placeholder
	ti.CharLimit = data.CharLimit
	ti.Width = data.Width

	if data.Password {
		ti.EchoMode = textinput.EchoPassword
		ti.EchoCharacter = data.Character
	}

	if data.Focus {
		ti.Focus()
	}

	if data.Blur {
		ti.Blur()
	}

	return ti
}
func NewModel() input.Model {
	return LoginInput()
}
