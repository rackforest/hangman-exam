package app

import (
	"fmt"
	"os"
	"strings"

	"hangman-exam/internal/game"
	"hangman-exam/internal/ui"
)

type App struct {
	game *game.Game
	ui   *ui.ConsoleUI
}

func NewApp() (*App, error) {
	g := game.NewGame("test", "abcdefghijklmnopqrstuvwxyz", 5)
	messages, err := ui.LoadMessages("i18n/hu.json")
	if err != nil {
		return nil, fmt.Errorf("failed to load messages: %w", err)
	}
	ui := ui.NewConsoleUI(os.Stdin, os.Stdout, *messages)

	app := &App{
		game: g,
		ui:   ui,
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
