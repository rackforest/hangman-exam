package app

import (
	"flag"
	"os"
	"strings"
)

type Config struct {
	WordFiles       []string
	MinWordLen      int
	MaxWordLen      int
	MaxWrongGuesses int
	LangFile        string
}

func ParseFlags() (*Config, error) {
	fs := flag.NewFlagSet("hangman", flag.ContinueOnError)

	wordFiles := fs.String("file", "data/fruits.txt", "Path to the word list file (can be comma-separated list of files).")
	minLen := fs.Int("minlen", 4, "Minimum word length.")
	maxLen := fs.Int("maxlen", 0, "Maximum word length (0 means no limit).")
	maxWrongGuesses := fs.Int("mistakes", 10, "Maximum number of allowed wrong guesses.")
	langFile := fs.String("lang", "i18n/en.json", "UI language file (e.g. 'i18n/en.json' or 'i18n/hu.json'').")

	if err := fs.Parse(os.Args[1:]); err != nil {
		return nil, err
	}

	files := strings.Split(*wordFiles, ",")

	return &Config{
		WordFiles:       files,
		MinWordLen:      *minLen,
		MaxWordLen:      *maxLen,
		MaxWrongGuesses: *maxWrongGuesses,
		LangFile:        *langFile,
	}, nil
}
