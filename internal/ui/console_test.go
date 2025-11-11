package ui

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/suite"

	"hangman-exam/internal/game"
)

type ConsoleTestSuite struct {
	suite.Suite
	reader   *strings.Reader
	writer   *bytes.Buffer
	ui       *ConsoleUI
	messages Messages
}

func TestConsole(t *testing.T) {
	suite.Run(t, &ConsoleTestSuite{})
}

func (s *ConsoleTestSuite) SetupSuite() {
	s.messages = Messages{
		Welcome:             "🎉 Welcome to Hangman! 🎉",
		StatusWord:          "Word:",
		StatusWrong:         "Mistakes: %s/%s",
		StatusWrongLetters:  "Wrong letters:",
		PromptGuess:         "Your guess: ",
		WinMessage:          "You won!",
		LoseMessage:         "You lost!",
		QuitMessage:         "Thanks for playing!",
		QuitHint:            "Press Ctrl+C to quit",
		ErrorAlreadyGuessed: "You already guessed %c",
		ErrorInvalidLength:  "Invalid length",
		ErrorInvalidLetter:  "Invalid letter",
		ErrorInvalid:        "Invalid guess: %s",
		WordWas:             "The word was: %s",
	}
}

func (s *ConsoleTestSuite) SetupTest() {
	s.writer = &bytes.Buffer{}
	s.reader = &strings.Reader{}
	s.ui = NewConsoleUI(s.reader, s.writer, s.messages)
}

func (s *ConsoleTestSuite) TestGetGuess() {
	s.reader = strings.NewReader("test\n")              // Re-initialize reader for specific input
	s.ui = NewConsoleUI(s.reader, s.writer, s.messages) // Re-create UI with new reader

	guess, err := s.ui.GetGuess()
	s.Assert().NoError(err)
	s.Assert().Equal("TEST", guess)
	s.Assert().Contains(s.writer.String(), "Your guess")
}

func (s *ConsoleTestSuite) TestDisplayWelcome() {
	s.ui.DisplayWelcome()
	s.Equal("\x1b[2J\x1b[H🎉 Welcome to Hangman! 🎉\n--------------------\n", s.writer.String())
}

func (s *ConsoleTestSuite) TestRender() {
	s.ui.Render(game.DisplayState{
		WordDisplay:  "a____",
		WrongGuesses: 3,
		MaxGuesses:   10,
		WrongLetters: []rune{'b', 'c'},
		Status:       game.StatusRunning,
	})
	expectedOutput := strings.Join([]string{
		"\x1b[2J\x1b[H🎉 Welcome to Hangman! 🎉\n--------------------\n",
		"Word: a____\nMistakes: 3/10\nWrong letters: bc\n--------------------\n",
	}, "")
	s.Equal(expectedOutput, s.writer.String())
}

func (s *ConsoleTestSuite) TestDisplayError() {
	s.Run("already guessed", func() {
		err := game.ErrAlreadyGuessed
		s.ui.DisplayError(err, "a")
		output := s.writer.String()
		s.Assert().Contains(output, "--------------------\n")
		s.Assert().Contains(output, "You already guessed a\n")
	})

	s.Run("invalid", func() {
		err := errors.New("some other error")
		s.ui.DisplayError(err, "abc")
		output := s.writer.String()
		s.Assert().Contains(output, "--------------------\n")
		s.Assert().Contains(output, "Invalid guess: abc\n")
	})
}

func (s *ConsoleTestSuite) TestDisplayResult() {

	s.Run("win", func() {
		state := game.DisplayState{
			WordDisplay:  "w o r d",
			WrongGuesses: 0,
			MaxGuesses:   7,
			WrongLetters: []rune{},
			Status:       game.StatusWon,
		}
		s.ui.DisplayResult(state, "word")
		output := s.writer.String()
		s.Assert().Contains(output, "You won!\n")
		s.Assert().Contains(output, "Welcome to Hangman!")
		s.Assert().Contains(output, "Word: w o r d")

	})

	s.Run("loss", func() {
		state := game.DisplayState{
			WordDisplay:  "_ _ _ _",
			WrongGuesses: 7,
			MaxGuesses:   7,
			WrongLetters: []rune{'a', 'b', 'c', 'd', 'e', 'f', 'g'},
			Status:       game.StatusLost,
		}

		s.ui.DisplayResult(state, "word")
		output := s.writer.String()
		s.Assert().Contains(output, "You lost!")
		s.Assert().Contains(output, "The word was: word")
		s.Assert().Contains(output, "Word: _ _ _ _")
	})
}

func (s *ConsoleTestSuite) TestDisplayQuitHint() {
	s.ui.DisplayQuitHint()
	s.Assert().Contains(s.writer.String(), "Press Ctrl+C to quit")
}

func (s *ConsoleTestSuite) TestDisplayQuitMessage() {
	s.ui.DisplayQuitMessage()
	s.Assert().Contains(s.writer.String(), "Thanks for playing!")
}
