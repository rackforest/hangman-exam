package main

import (
	"fmt"
	"os"

	"hangman-exam/internal/app"
)

func main() {
	config, err := app.ParseFlags(os.Args[1:])

	if err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "Error parsing flags: %v\n", err)
		os.Exit(1)
	}
	a, err := app.NewApp(*config, os.Stdin, os.Stdout)
	if err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "Error initializing app: %v\n", err)
		os.Exit(1)
	}
	if err := a.Start(); err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "Error running app: %v\n", err)
		os.Exit(1)
	}
}
