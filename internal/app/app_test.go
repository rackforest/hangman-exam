package app

import (
	"testing"

	"github.com/stretchr/testify/suite"
)

type AppTestSuite struct {
	suite.Suite
	config Config
}

func TestApp(t *testing.T) {
	suite.Run(t, new(AppTestSuite))
}

func (s *AppTestSuite) SetupSuite() {
	s.config = Config{
		WordFiles:       []string{"testdata/animals.txt"},
		MinWordLen:      0,
		MaxWordLen:      0,
		MaxWrongGuesses: 5,
		LangFile:        "testdata/en.json",
	}
}

func (s *AppTestSuite) TestNewApp() {
	app, err := NewApp(s.config)
	s.NoError(err)
	s.NotNil(app)
}
