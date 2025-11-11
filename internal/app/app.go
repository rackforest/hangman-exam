package app

import (
	"fmt"
	"io"
	"strings"

	"hangman-exam/internal/game"
	"hangman-exam/internal/ui"
	"hangman-exam/internal/wordlist"
)

type Game interface {
	GetDisplayState() game.DisplayState
	GetSecretWord() string
	MakeGuess(guess string) error
}

type UI interface {
	DisplayWelcome()
	Render(state game.DisplayState)
	GetGuess() (string, error)
	DisplayError(err error, guess string)
	DisplayResult(state game.DisplayState, secretWord string)
	DisplayQuitHint()
	DisplayQuitMessage()
}

type App struct {
	game     Game
	ui       UI
	messages *ui.Messages
}

func NewApp(config Config, reader io.Reader, writer io.Writer) (*App, error) {

	wl, err := wordlist.NewWordList(wordlist.WordListParameters{
		FileNames:     config.WordFiles,
		MinWordLength: config.MinWordLen,
		MaxWordLength: config.MaxWordLen,
	})

	if err != nil {
		return nil, fmt.Errorf("failed to load word list: %w", err)
	}

	messages, err := ui.LoadMessages(config.LangFile)
	if err != nil {
		return nil, fmt.Errorf("failed to load messages: %w", err)
	}

	app := &App{
		game:     game.NewGame(wl.GetRandomWord(), messages.Alphabet, config.MaxWrongGuesses),
		ui:       ui.NewConsoleUI(reader, writer, *messages),
		messages: messages,
	}

	return app, nil
}

func (a *App) Start() error {
	a.ui.DisplayWelcome()
	return a.mainLoop()
}

func (a *App) mainLoop() error {
	quitCommand := strings.ToUpper(a.messages.QuitCommand)
	for {
		currentState := a.game.GetDisplayState()
		a.ui.Render(currentState)

		if currentState.Status == game.StatusWon || currentState.Status == game.StatusLost {
			a.ui.DisplayResult(currentState, a.game.GetSecretWord())
			break
		}

		a.ui.DisplayQuitHint()
		guess, err := a.ui.GetGuess()
		if err != nil {
			return fmt.Errorf("error reading input: %w", err)
		}

		if guess == quitCommand {
			a.ui.DisplayQuitMessage()
			break
		}

		err = a.game.MakeGuess(guess)
		if err != nil {
			a.ui.DisplayError(err, guess)
		}
	}

	return nil
}
