package input

import (
	"github.com/charmbracelet/bubbles/textinput"
)

type Model struct {
	Input      []textinput.Model
	Quitting   bool
	Focused    int
	Width      int
	Height     int
	Card       string
	TotalItems int
}
