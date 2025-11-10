package ui

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stretchr/testify/suite"
)

type ConsoleTestSuite struct {
	suite.Suite
	writer *bytes.Buffer
}

func TestConsole(t *testing.T) {
	suite.Run(t, &ConsoleTestSuite{})
}

func (s *ConsoleTestSuite) SetupTest() {
	s.writer = new(bytes.Buffer)
}

func (s *ConsoleTestSuite) TestDisplayWelcome() {
	ui := NewConsoleUI(s.writer)
	ui.DisplayWelcome()
	s.Equal("\x1b[2J\x1b[H🎉 Welcome to Hangman! 🎉\n--------------------\n", s.writer.String())
}

func (s *ConsoleTestSuite) TestRender() {
	ui := NewConsoleUI(s.writer)
	ui.Render(DisplayState{
		WordDisplay:  "a____",
		WrongGuesses: 3,
		MaxGuesses:   10,
		WrongLetters: []rune{'b', 'c'},
		Status:       StatusRunning,
	})
	expectedOutput := strings.Join([]string{
		"\x1b[2J\x1b[H🎉 Welcome to Hangman! 🎉\n--------------------\n",
		"Word: a____\nWrong guesses: 3/10\nWrong letters: bc\n--------------------\n",
	}, "")
	s.Equal(expectedOutput, s.writer.String())
}
