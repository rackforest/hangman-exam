package game

import (
	"errors"
	"strings"
	"unicode"
)

type GameStatus int

const (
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

type Game struct {
	secretWord      []rune
	displayWord     []rune
	wrongLetters    []rune
	guessedLetters  map[rune]bool
	wrongGuesses    int
	maxWrongGuesses int
	alphabetRunes   map[rune]bool
	status          GameStatus
}

func NewGame(secretWord string, alphabet string, maxWrongGuesses int) *Game {
	secretRunes := []rune(strings.ToLower(secretWord))

	displayRunes := make([]rune, len(secretRunes))
	ucSecretRunes := make([]rune, len(secretRunes))

	alphabetRunes := make(map[rune]bool)
	guessedLetters := make(map[rune]bool)

	for i, r := range secretRunes {
		displayRunes[i] = '_'
		ucSecretRunes[i] = unicode.ToUpper(r)
	}

	for _, r := range alphabet {
		alphabetRunes[unicode.ToUpper(r)] = true
	}

	return &Game{
		secretWord:      ucSecretRunes,
		displayWord:     displayRunes,
		guessedLetters:  guessedLetters,
		maxWrongGuesses: maxWrongGuesses,
		alphabetRunes:   alphabetRunes,
	}
}

func (g *Game) GetDisplayState() DisplayState {
	letters := make([]string, len(g.displayWord))
	for i, r := range g.displayWord {
		letters[i] = string(r)
	}
	wordDisplay := strings.Join(letters, " ")

	return DisplayState{
		WordDisplay:  wordDisplay,
		WrongGuesses: g.wrongGuesses,
		MaxGuesses:   g.maxWrongGuesses,
		WrongLetters: g.wrongLetters,
		Status:       g.status,
	}
}

func (g *Game) GetSecretWord() string {
	return string(g.secretWord)
}

func (g *Game) MakeGuess(input string) error {
	if g.status != StatusRunning {
		return nil
	}

	guess, err := g.validateInput(input)
	if err != nil {
		return err
	}

	g.guessedLetters[guess] = true
	letterFound := false

	for i, char := range g.secretWord {
		if char == guess {
			g.displayWord[i] = guess
			letterFound = true
		}
	}

	if !letterFound {
		g.wrongGuesses++
		g.wrongLetters = append(g.wrongLetters, guess)
	}

	g.updateStatus()
	return nil
}

func (g *Game) updateStatus() {
	if g.status != StatusRunning {
		return
	}

	won := true
	for _, r := range g.displayWord {
		if r == '_' {
			won = false
			break
		}
	}

	if won {
		g.status = StatusWon
	} else if g.wrongGuesses >= g.maxWrongGuesses {
		g.status = StatusLost
	}
}

func (g *Game) validateInput(input string) (rune, error) {
	runes := []rune(input)
	if len(runes) != 1 {
		return 0, ErrInvalidLength
	}

	guess := unicode.ToUpper(runes[0])

	if !g.alphabetRunes[guess] {
		return 0, ErrInvalidLetter
	}

	if g.guessedLetters[guess] {
		return 0, ErrAlreadyGuessed
	}

	return guess, nil
}
