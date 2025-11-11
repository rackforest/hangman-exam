package app

import (
	"testing"

	"github.com/stretchr/testify/suite"
)

type ConfigTestSuite struct {
	suite.Suite
}

func TestConfig(t *testing.T) {
	suite.Run(t, new(ConfigTestSuite))
}

func (s *ConfigTestSuite) TestParseFlags() {
	s.Run("default values", func() {
		args := []string{}
		config, err := ParseFlags(args)
		s.NoError(err)
		s.NotNil(config)

		s.Equal([]string{"data/fruits.txt"}, config.WordFiles)
		s.Equal(4, config.MinWordLen)
		s.Equal(0, config.MaxWordLen)
		s.Equal(10, config.MaxWrongGuesses)
		s.Equal("i18n/en.json", config.LangFile)
	})

	s.Run("custom values", func() {
		args := []string{
			"-file", "data/animals.txt,data/vegetables.txt",
			"-minlen", "5",
			"-maxlen", "15",
			"-mistakes", "7",
			"-lang", "i18n/hu.json",
		}

		config, err := ParseFlags(args)
		s.NoError(err)
		s.NotNil(config)

		s.Equal([]string{"data/animals.txt", "data/vegetables.txt"}, config.WordFiles)
		s.Equal(5, config.MinWordLen)
		s.Equal(15, config.MaxWordLen)
		s.Equal(7, config.MaxWrongGuesses)
		s.Equal("i18n/hu.json", config.LangFile)
	})

	s.Run("invalid file", func() {
		args := []string{"-minlen", "abc"}
		config, err := ParseFlags(args)
		s.Error(err)
		s.Nil(config)
		s.ErrorContains(err, "invalid value \"abc\" for flag -minlen")
	})

	s.Run("help", func() {
		args := []string{"-h"}
		config, err := ParseFlags(args)
		s.Error(err)
		s.Nil(config)
		s.ErrorContains(err, "flag: help requested")
	})
}
