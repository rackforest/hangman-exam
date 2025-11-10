package wordlist

import (
	"math/rand"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/suite"
)

type WordListTestSuite struct {
	suite.Suite
	newWordListCases   map[string]WordsListCase
	getRandomWordCases map[string]getRandomWordCase
}

type WordsListCase struct {
	WordListParameters
	expectedWords []string
	expectedError string
}

type getRandomWordCase struct {
	WordListParameters
	seed          int64
	expectedWords []string
}

func TestWordList(t *testing.T) {
	suite.Run(t, new(WordListTestSuite))
}

func (s *WordListTestSuite) SetupSuite() {
	s.newWordListCases = map[string]WordsListCase{
		"multiple files without length filter": {
			WordListParameters{
				FileNames: []string{
					filepath.Join("testdata", "animals.txt"),
					filepath.Join("testdata", "fruits.txt"),
					filepath.Join("testdata", "empty.txt"),
				},
				MinWordLength: 0,
				MaxWordLength: 0,
			},
			[]string{"cat", "dog", "duck", "elephant", "apple", "banana", "orange", "pear"},
			"",
		},
		"multiple files with minimum length": {
			WordListParameters{
				FileNames: []string{
					filepath.Join("testdata", "animals.txt"),
					filepath.Join("testdata", "fruits.txt"),
					filepath.Join("testdata", "empty.txt"),
				},
				MinWordLength: 4,
				MaxWordLength: 0,
			},
			[]string{"duck", "elephant", "apple", "banana", "orange", "pear"},
			"",
		},
		"multiple files with maximum length": {
			WordListParameters{
				FileNames: []string{
					filepath.Join("testdata", "animals.txt"),
					filepath.Join("testdata", "fruits.txt"),
					filepath.Join("testdata", "empty.txt"),
				},
				MinWordLength: 0,
				MaxWordLength: 4,
			},
			[]string{"cat", "dog", "duck", "pear"},
			"",
		},
		"multiple files with both minimum and maximum length": {
			WordListParameters{
				FileNames: []string{
					filepath.Join("testdata", "animals.txt"),
					filepath.Join("testdata", "fruits.txt"),
					filepath.Join("testdata", "empty.txt"),
				},
				MinWordLength: 4,
				MaxWordLength: 4,
			},
			[]string{"duck", "pear"},
			"",
		},
		"missing file": {
			WordListParameters{
				FileNames: []string{
					filepath.Join("testdata", "nonexistent.txt"),
				},
				MinWordLength: 0,
				MaxWordLength: 0,
			},
			nil,
			"could not open file",
		},
		"one empty file": {
			WordListParameters{
				FileNames: []string{
					filepath.Join("testdata", "empty.txt"),
				},
				MinWordLength: 0,
				MaxWordLength: 0,
			},
			nil,
			"word list is empty",
		},
		"every word filtered out": {
			WordListParameters{
				FileNames: []string{
					filepath.Join("testdata", "empty.txt"),
				},
				MinWordLength: 0,
				MaxWordLength: 2,
			},
			nil,
			"word list is empty",
		},
	}

	s.getRandomWordCases = map[string]getRandomWordCase{
		"deterministic seed": {
			WordListParameters{
				FileNames: []string{
					filepath.Join("testdata", "animals.txt"),
				},
				MinWordLength: 0,
				MaxWordLength: 0,
			},
			12,
			[]string{"dog", "elephant", "duck"},
		},
	}
}

func (s *WordListTestSuite) TestNewWordList() {
	for k, c := range s.newWordListCases {
		s.Run(k, func() {
			wl, err := NewWordList(c.WordListParameters)
			if c.expectedError != "" {
				s.ErrorContains(err, c.expectedError)
			} else {
				s.NoError(err)
				s.Equal(c.expectedWords, wl.words)
			}
		})
	}
}

func (s *WordListTestSuite) TestGetRandomWord() {
	for k, c := range s.getRandomWordCases {
		s.Run(k, func() {
			wl, err := NewWordList(c.WordListParameters)
			s.NoError(err)
			wl.rnd = rand.New(rand.NewSource(c.seed))
			for _, ew := range c.expectedWords {
				rw := wl.GetRandomWord()
				s.Equal(ew, rw)
			}
		})
	}
}
