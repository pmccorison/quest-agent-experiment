package menu

type MenuInterface interface {
	Display()
	HandleInput(input string) InputResult
}

type InputResult struct {
	ExitApplication bool
	NextInterface   MenuInterface
}
