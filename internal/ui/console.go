package ui

import (
	"fmt"
	"io"
	"time"

	"github.com/fatih/color"
)

type GameStatus int

const (
	separator     = "--------------------"
	pauseDuration = 1 * time.Second

	StatusRunning GameStatus = iota
	StatusWon
	StatusLost
)

type DisplayState struct {
	WordDisplay  string
	WrongGuesses int
	MaxGuesses   int
	WrongLetters []rune
	Status       GameStatus
}

type ConsoleUI struct {
	messages Messages
	//reader *bufio.Reader
	writer io.Writer

	green  func(a ...interface{}) string
	red    func(a ...interface{}) string
	yellow func(a ...interface{}) string
	cyan   func(a ...interface{}) string
	bold   func(a ...interface{}) string
}

func NewConsoleUI(writer io.Writer, messages Messages) *ConsoleUI {
	return &ConsoleUI{
		messages: messages,
		writer:   writer,
		green:    color.New(color.FgGreen, color.Bold).SprintFunc(),
		red:      color.New(color.FgRed, color.Bold).SprintFunc(),
		yellow:   color.New(color.FgYellow).SprintFunc(),
		cyan:     color.New(color.FgCyan).SprintFunc(),
		bold:     color.New(color.Bold).SprintFunc(),
	}
}

func (ui *ConsoleUI) DisplayWelcome() {
	ui.clearScreen()
	ui.printf("%s\n", ui.bold(ui.messages.Welcome))
	ui.printf("%s\n", separator)
	pause(pauseDuration)
}

func (ui *ConsoleUI) Render(state DisplayState) {
	ui.clearScreen()
	ui.printf("%s\n", ui.bold(ui.messages.Welcome))
	ui.printf("%s\n", separator)

	ui.printf("%s %s\n", ui.bold(ui.messages.StatusWord), ui.bold(state.WordDisplay))

	statusWrongMsg := fmt.Sprintf(ui.messages.StatusWrong,
		ui.red(fmt.Sprintf("%d", state.WrongGuesses)),
		ui.bold(fmt.Sprintf("%d", state.MaxGuesses)))
	ui.printf("%s\n", statusWrongMsg)

	if len(state.WrongLetters) > 0 {
		ui.printf("%s %s\n", ui.bold(ui.messages.StatusWrongLetters), ui.red(string(state.WrongLetters)))
	}
	ui.printf("%s\n", separator)
}

func (ui *ConsoleUI) clearScreen() {
	ui.printf("\x1b[2J\x1b[H")
}

func (ui *ConsoleUI) printf(format string, a ...interface{}) {
	_, _ = fmt.Fprintf(ui.writer, format, a...)
}

func pause(d time.Duration) {
	time.Sleep(d)
}
