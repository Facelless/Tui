package input

type InputData struct {
	Placeholder string
	CharLimit   int
	Width       int
	Password    bool
	Character   rune
	Focus       bool
	Blur        bool
}
