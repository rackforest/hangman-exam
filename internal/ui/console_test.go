package ui

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stretchr/testify/suite"
)

type ConsoleTestSuite struct {
	suite.Suite
	writer   *bytes.Buffer
	messages Messages
}

func TestConsole(t *testing.T) {
	suite.Run(t, &ConsoleTestSuite{})
}

func (s *ConsoleTestSuite) SetupSuite() {
	s.messages = Messages{
		Welcome:            "🎉 Welcome to Hangman! 🎉",
		StatusWord:         "Word:",
		StatusWrong:        "Mistakes: %s/%s",
		StatusWrongLetters: "Wrong letters:",
	}
}

func (s *ConsoleTestSuite) SetupTest() {
	s.writer = new(bytes.Buffer)
}

func (s *ConsoleTestSuite) TestDisplayWelcome() {
	ui := NewConsoleUI(s.writer, s.messages)
	ui.DisplayWelcome()
	s.Equal("\x1b[2J\x1b[H🎉 Welcome to Hangman! 🎉\n--------------------\n", s.writer.String())
}

func (s *ConsoleTestSuite) TestRender() {
	ui := NewConsoleUI(s.writer, s.messages)
	ui.Render(DisplayState{
		WordDisplay:  "a____",
		WrongGuesses: 3,
		MaxGuesses:   10,
		WrongLetters: []rune{'b', 'c'},
		Status:       StatusRunning,
	})
	expectedOutput := strings.Join([]string{
		"\x1b[2J\x1b[H🎉 Welcome to Hangman! 🎉\n--------------------\n",
		"Word: a____\nMistakes: 3/10\nWrong letters: bc\n--------------------\n",
	}, "")
	s.Equal(expectedOutput, s.writer.String())
}
