package ui

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strings"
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

var (
	ErrAlreadyGuessed = errors.New("you already guessed that letter")
	ErrInvalidLength  = errors.New("input must be one character")
	ErrInvalidLetter  = errors.New("input must be a letter from the allowed alphabet")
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
	reader   *bufio.Reader
	writer   io.Writer

	green  func(a ...interface{}) string
	red    func(a ...interface{}) string
	yellow func(a ...interface{}) string
	cyan   func(a ...interface{}) string
	bold   func(a ...interface{}) string
}

func NewConsoleUI(reader io.Reader, writer io.Writer, messages Messages) *ConsoleUI {
	return &ConsoleUI{
		messages: messages,
		reader:   bufio.NewReader(reader),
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

func (ui *ConsoleUI) GetGuess() (string, error) {
	ui.printf("%s ", ui.yellow(ui.messages.PromptGuess))
	input, err := ui.reader.ReadString('\n')
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(input), nil
}

func (ui *ConsoleUI) DisplayError(err error, guess string) {
	ui.printf("%s\n", separator)
	var errMsg string
	switch {
	case errors.Is(err, ErrAlreadyGuessed):
		errMsg = fmt.Sprintf(ui.messages.ErrorAlreadyGuessed, []rune(guess)[0])
	case errors.Is(err, ErrInvalidLength):
		errMsg = ui.messages.ErrorInvalidLength
	case errors.Is(err, ErrInvalidLetter):
		errMsg = ui.messages.ErrorInvalidLetter
	default:
		errMsg = fmt.Sprintf(ui.messages.ErrorInvalid, guess)
	}
	ui.printf("%s\n", ui.red(fmt.Sprintf("%s %s", ui.messages.ErrorHeader, errMsg)))

	pause(pauseDuration)
}

func (ui *ConsoleUI) DisplayResult(state DisplayState, secretWord string) {
	ui.Render(state)

	if state.Status == StatusWon {
		ui.printf("%s\n", ui.green(ui.messages.WinMessage))
	} else if state.Status == StatusLost {
		ui.printf("%s\n", ui.red(ui.messages.LoseMessage))
		ui.printf(ui.messages.WordWas+"\n", ui.bold(secretWord))
		ui.printf("\n")
	}
}

func (ui *ConsoleUI) DisplayQuitHint() {
	ui.printf("%s\n", ui.cyan(ui.messages.QuitHint))
}

func (ui *ConsoleUI) DisplayQuitMessage() {
	ui.printf("%s\n", ui.bold(ui.messages.QuitMessage))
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
