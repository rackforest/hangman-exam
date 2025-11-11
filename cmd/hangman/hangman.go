package main

import (
	"fmt"
	"os"

	"hangman-exam/internal/app"
)

func main() {
	a, err := app.NewApp()
	if err != nil {
		fmt.Printf("Error initializing app: %v\n", err)
		os.Exit(1)
	}
	if err := a.Start(); err != nil {
		fmt.Printf("Error running app: %v\n", err)
		os.Exit(1)
	}
}
