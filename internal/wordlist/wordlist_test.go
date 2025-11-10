package wordlist

import (
	"testing"

	"github.com/stretchr/testify/suite"
)

type WordListTestSuite struct {
	suite.Suite
}

func TestWordList(t *testing.T) {
	suite.Run(t, new(WordListTestSuite))
}

func (s *WordListTestSuite) TestGetRandomWord() {
	wl := NewWordList()
	s.Equal("randomword", wl.GetRandomWord())
}
