package app

import (
	"fmt"
	"os"
	"strings"

	"hangman-exam/internal/game"
	"hangman-exam/internal/ui"
	"hangman-exam/internal/wordlist"
)

type App struct {
	game *game.Game
	ui   *ui.ConsoleUI
}

func NewApp(config Config) (*App, error) {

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
		game: game.NewGame(wl.GetRandomWord(), messages.Alphabet, config.MaxWrongGuesses),
		ui:   ui.NewConsoleUI(os.Stdin, os.Stdout, *messages),
	}

	return app, nil
}

func (a *App) Start() error {
	a.ui.DisplayWelcome()
	return a.mainLoop()
}

func (a *App) mainLoop() error {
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

		if strings.ToLower(guess) == "quit" || strings.ToLower(guess) == "exit" {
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
