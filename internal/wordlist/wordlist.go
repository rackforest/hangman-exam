package wordlist

type WordProvider interface {
	GetRandomWord() string
}

type WordList struct{}

func NewWordList() *WordList {
	return &WordList{}
}

func (w *WordList) GetRandomWord() string {
	return "randomword"
}
