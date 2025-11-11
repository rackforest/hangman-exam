package ui

import (
	"encoding/json"
	"fmt"
	"os"
)

type Messages struct {
	Welcome             string `json:"welcome"`
	StatusWord          string `json:"statusWord"`
	StatusWrong         string `json:"statusWrong"`
	StatusWrongLetters  string `json:"statusWrongLetters"`
	PromptGuess         string `json:"promptGuess"`
	WinMessage          string `json:"winMessage"`
	LoseMessage         string `json:"loseMessage"`
	WordWas             string `json:"wordWas"`
	QuitMessage         string `json:"quitMessage"`
	QuitHint            string `json:"quitHint"`
	QuitCommand         string `json:"quitCommand"`
	ErrorHeader         string `json:"errorHeader"`
	ErrorInvalid        string `json:"errorInvalid"`
	ErrorAlreadyGuessed string `json:"errorAlreadyGuessed"`
	ErrorInvalidLength  string `json:"errorInvalidLength"`
	ErrorInvalidLetter  string `json:"errorInvalidLetter"`
	Alphabet            string `json:"alphabet"`
}

func LoadMessages(filename string) (*Messages, error) {
	file, err := os.Open(filename) // #nosec G304
	if err != nil {
		return nil, fmt.Errorf("could not open language file '%s': %w", filename, err)
	}
	defer file.Close()

	var messages Messages
	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&messages); err != nil {
		return nil, fmt.Errorf("could not parse language file '%s': %w", filename, err)
	}

	return &messages, nil
}
