package main

import (
	"fmt"
	"os"

	"hangman-exam/internal/app"
)

func main() {
	config, err := app.ParseFlags()
	if err != nil {
		fmt.Printf("Error parsing flags: %v\n", err)
		os.Exit(1)
	}
	a, err := app.NewApp(*config, os.Stdin, os.Stdout)
	if err != nil {
		fmt.Printf("Error initializing app: %v\n", err)
		os.Exit(1)
	}
	if err := a.Start(); err != nil {
		fmt.Printf("Error running app: %v\n", err)
		os.Exit(1)
	}
}
