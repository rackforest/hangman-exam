package game

import (
	"testing"

	"github.com/stretchr/testify/suite"
)

type GameTestSuite struct {
	suite.Suite
	allowedLetters string
}

func TestGame(t *testing.T) {
	suite.Run(t, new(GameTestSuite))
}

func (s *GameTestSuite) SetupTest() {
	s.allowedLetters = "abcdefghijklmnopqrstuvwxyz"
}

func (s *GameTestSuite) TestNewGame() {
	g := NewGame("hangman", "a", 10)
	s.Require().NotNil(g)
	s.Equal("HANGMAN", string(g.secretWord))
	s.Equal(10, g.maxWrongGuesses)
	s.Equal(StatusRunning, g.status)
	s.Equal("_______", string(g.displayWord))
	s.Empty(g.wrongLetters)
	s.Empty(g.guessedLetters)
	s.Equal(map[int32]bool(map[int32]bool{65: true}), g.alphabetRunes)
}

func (s *GameTestSuite) TestMakeGuess() {

	s.Run("correct keep running", func() {
		g := NewGame("test", s.allowedLetters, 5)
		err := g.MakeGuess("t")
		s.NoError(err)

		state := g.GetDisplayState()
		s.Equal("T _ _ T", state.WordDisplay)
		s.Equal(0, state.WrongGuesses)
		s.Empty(state.WrongLetters)
		s.Equal(StatusRunning, state.Status)
	})

	s.Run("correct win", func() {
		g := NewGame("go", s.allowedLetters, 5)
		err := g.MakeGuess("g")
		s.NoError(err)
		err = g.MakeGuess("o")
		s.NoError(err)
		err = g.MakeGuess("s")
		s.NoError(err)
		state := g.GetDisplayState()
		s.Equal("G O", state.WordDisplay)
		s.Equal(0, state.WrongGuesses)
		s.Empty(state.WrongLetters)
		s.Equal(StatusWon, state.Status)
	})

	s.Run("incorrect run", func() {
		g := NewGame("go", s.allowedLetters, 5)
		err := g.MakeGuess("r")
		s.NoError(err)
		state := g.GetDisplayState()
		s.Equal("_ _", state.WordDisplay)
		s.Equal(1, state.WrongGuesses)
		s.Equal([]rune{'R'}, state.WrongLetters)
		s.Equal(StatusRunning, state.Status)
	})

	s.Run("already guessed", func() {
		g := NewGame("go", s.allowedLetters, 5)
		err := g.MakeGuess("r")
		s.NoError(err)
		err = g.MakeGuess("r")
		s.ErrorContains(err, ErrAlreadyGuessed.Error())
		state := g.GetDisplayState()
		s.Equal("_ _", state.WordDisplay)
		s.Equal(1, state.WrongGuesses)
		s.Equal([]rune{'R'}, state.WrongLetters)
		s.Equal(StatusRunning, state.Status)
	})

	s.Run("invalid input", func() {
		g := NewGame("go", s.allowedLetters, 5)
		err := g.MakeGuess("á")
		s.ErrorContains(err, ErrInvalidLetter.Error())
		state := g.GetDisplayState()
		s.Equal("_ _", state.WordDisplay)
		s.Equal(0, state.WrongGuesses)
		s.Empty(state.WrongLetters)
		s.Equal(StatusRunning, state.Status)
	})

	s.Run("invalid length", func() {
		g := NewGame("go", s.allowedLetters, 5)
		err := g.MakeGuess("ad")
		s.ErrorContains(err, ErrInvalidLength.Error())
		state := g.GetDisplayState()
		s.Equal("_ _", state.WordDisplay)
		s.Equal(0, state.WrongGuesses)
		s.Empty(state.WrongLetters)
		s.Equal(StatusRunning, state.Status)
	})

}
