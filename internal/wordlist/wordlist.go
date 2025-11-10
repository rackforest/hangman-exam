package wordlist

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"strings"
	"time"
	"unicode/utf8"
)

type WordProvider interface {
	GetRandomWord() string
}

type WordListParameters struct {
	FileNames     []string
	MinWordLength int
	MaxWordLength int
	// TODO: A profanity filter list may be useful
}

type WordList struct {
	parameters WordListParameters
	words      []string
	rnd        *rand.Rand
}

func NewWordList(params WordListParameters) (*WordList, error) {
	wl := &WordList{
		parameters: params,
		rnd:        rand.New(rand.NewSource(time.Now().UnixNano())), // #nosec G404
	}

	var err error
	wl.words, err = loadWordsFromFiles(params.FileNames, params.MinWordLength, params.MaxWordLength)
	if err != nil {
		return nil, err
	}

	if len(wl.words) < 1 {
		return nil, fmt.Errorf("word list is empty")
	}

	return wl, nil
}

func (wl *WordList) GetRandomWord() string {
	word := wl.words[wl.rnd.Intn(len(wl.words))]
	return word
}

func loadWordsFromFiles(fileNames []string, minLength int, maxLength int) ([]string, error) {
	var words []string
	for _, f := range fileNames {
		newWords, err := loadWordsFromFile(f, minLength, maxLength)
		if err != nil {
			return nil, err
		}
		words = append(words, newWords...)
	}

	return words, nil
}

func loadWordsFromFile(filename string, minLength int, maxLength int) ([]string, error) {
	file, err := os.Open(filename) // #nosec G304
	if err != nil {
		return nil, fmt.Errorf("could not open file '%s': %w", filename, err)
	}
	defer file.Close()

	var words []string
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		if line == "" {
			continue
		}

		if utf8.RuneCountInString(line) < minLength {
			continue
		}

		if maxLength > 0 && utf8.RuneCountInString(line) > maxLength {
			continue
		}

		words = append(words, line)
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error reading file '%s': %w", filename, err)
	}

	return words, nil
}
