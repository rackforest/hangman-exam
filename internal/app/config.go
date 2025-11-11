package app

type Config struct {
	WordFiles       []string
	MinWordLen      int
	MaxWordLen      int
	MaxWrongGuesses int
	LangFile        string
}
