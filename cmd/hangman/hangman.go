package main

import (
	"fmt"
	"os"

	"hangman-exam/internal/app"
)

func main() {
	config := app.Config{
		WordFiles:       []string{"internal/wordlist/testdata/animals.txt", "internal/wordlist/testdata/fruits.txt"},
		LangFile:        "i18n/en.json",
		MinWordLen:      3,
		MaxWordLen:      10,
		MaxWrongGuesses: 5,
	}
	a, err := app.NewApp(config, os.Stdin, os.Stdout)
	if err != nil {
		fmt.Printf("Error initializing app: %v\n", err)
		os.Exit(1)
	}
	if err := a.Start(); err != nil {
		fmt.Printf("Error running app: %v\n", err)
		os.Exit(1)
	}
}
