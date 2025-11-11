package app

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"

	"hangman-exam/internal/game"
	"hangman-exam/internal/ui"
)

// Ensure mocks implement their interfaces.
var _ Game = (*MockGame)(nil)
var _ UI = (*MockUI)(nil)

type AppTestSuite struct {
	suite.Suite
	mockGame *MockGame
	mockUI   *MockUI
}

func TestApp(t *testing.T) {
	suite.Run(t, new(AppTestSuite))
}

func (s *AppTestSuite) SetupTest() {
	s.mockGame = new(MockGame)
	s.mockUI = new(MockUI)
}

func (s *AppTestSuite) TestNewApp() {
	app, err := NewApp(Config{
		WordFiles:       []string{filepath.Join("testdata", "animals.txt")},
		MinWordLen:      0,
		MaxWordLen:      0,
		MaxWrongGuesses: 0,
		LangFile:        filepath.Join("testdata", "en.json"),
	},
		nil,
		nil,
	)

	s.NoError(err)
	s.NotNil(app)
}

func (s *AppTestSuite) TestStart() {
	app := &App{
		game: s.mockGame,
		ui:   s.mockUI,
		messages: &ui.Messages{
			QuitCommand: "quit",
		},
	}

	s.Run("won", func() {
		winState := game.DisplayState{Status: game.StatusWon}
		secretWord := "WIN"

		s.mockUI.On("DisplayWelcome").Return().Once()
		s.mockGame.On("GetSecretWord").Return(secretWord).Once()
		s.mockGame.On("GetDisplayState").Return(winState).Once()
		s.mockUI.On("Render", winState).Return().Once()
		s.mockUI.On("DisplayResult", winState, secretWord).Return().Once()

		err := app.Start()
		s.NoError(err)

		s.mockGame.AssertExpectations(s.T())
		s.mockUI.AssertExpectations(s.T())
	})

	s.Run("lost", func() {
		winState := game.DisplayState{Status: game.StatusLost}
		secretWord := "WIN"

		s.mockUI.On("DisplayWelcome").Return().Once()
		s.mockGame.On("GetSecretWord").Return(secretWord).Once()
		s.mockGame.On("GetDisplayState").Return(winState).Once()
		s.mockUI.On("Render", winState).Return().Once()
		s.mockUI.On("DisplayResult", winState, secretWord).Return().Once()

		err := app.Start()
		s.NoError(err)

		s.mockGame.AssertExpectations(s.T())
		s.mockUI.AssertExpectations(s.T())
	})

	s.Run("quit", func() {
		winState := game.DisplayState{Status: game.StatusRunning}

		s.mockUI.On("DisplayWelcome").Return().Once()
		s.mockGame.On("GetDisplayState").Return(winState).Once()
		s.mockUI.On("Render", winState).Return().Once()
		s.mockUI.On("DisplayQuitHint").Return().Once()
		s.mockUI.On("GetGuess").Return("QUIT", nil).Once()
		s.mockUI.On("DisplayQuitMessage").Return().Once()
		err := app.Start()
		s.NoError(err)

		s.mockGame.AssertExpectations(s.T())
		s.mockUI.AssertExpectations(s.T())
	})

	s.Run("make guess and exit", func() {
		winState := game.DisplayState{Status: game.StatusRunning}

		s.mockUI.On("DisplayWelcome").Return().Once()
		s.mockGame.On("GetDisplayState").Return(winState).Times(2)
		s.mockUI.On("Render", winState).Return().Times(2)
		s.mockUI.On("DisplayQuitHint").Return().Times(2)
		s.mockUI.On("GetGuess").Return("E", nil).Once()
		s.mockGame.On("MakeGuess", "E").Return(game.ErrAlreadyGuessed).Once()
		s.mockUI.On("DisplayError", error(game.ErrAlreadyGuessed), "E").Return().Once()

		s.mockUI.On("GetGuess").Return("QUIT", nil).Once()
		s.mockUI.On("DisplayQuitMessage").Return().Once()

		err := app.Start()
		s.NoError(err)

		s.mockGame.AssertExpectations(s.T())
		s.mockUI.AssertExpectations(s.T())
	})
}

type MockGame struct {
	mock.Mock
}

func (m *MockGame) GetDisplayState() game.DisplayState {
	args := m.Called()
	return args.Get(0).(game.DisplayState)
}

func (m *MockGame) GetSecretWord() string {
	args := m.Called()
	return args.String(0)
}

func (m *MockGame) MakeGuess(guess string) error {
	args := m.Called(guess)
	return args.Error(0)
}

type MockUI struct {
	mock.Mock
}

func (m *MockUI) DisplayWelcome() {
	m.Called()
}

func (m *MockUI) Render(state game.DisplayState) {
	m.Called(state)
}

func (m *MockUI) GetGuess() (string, error) {
	args := m.Called()
	return args.String(0), args.Error(1)
}

func (m *MockUI) DisplayError(err error, guess string) {
	m.Called(err, guess)
}

func (m *MockUI) DisplayResult(state game.DisplayState, secretWord string) {
	m.Called(state, secretWord)
}

func (m *MockUI) DisplayQuitHint() {
	m.Called()
}

func (m *MockUI) DisplayQuitMessage() {
	m.Called()
}
