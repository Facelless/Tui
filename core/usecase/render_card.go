package usecase

import (
	"tui/core/domain/input"
)

func Render(m *input.Model) {
	AuthLoginHandler(m)
}
