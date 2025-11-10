package ui

type Messages struct {
	Welcome             string `json:"welcome"`
	StatusWord          string `json:"status_word"`
	StatusWrong         string `json:"status_wrong"`
	StatusWrongLetters  string `json:"status_wrong_letters"`
	PromptGuess         string `json:"prompt_guess"`
	WinMessage          string `json:"win_message"`
	LoseMessage         string `json:"lose_message"`
	WordWas             string `json:"word_was"`
	QuitMessage         string `json:"quitMessage"`
	QuitHint            string `json:"quitHint"`
	ErrorHeader         string `json:"errorHeader"`
	ErrorInvalid        string `json:"errorInvalid"`
	ErrorAlreadyGuessed string `json:"errorAlreadyGuessed"`
	ErrorInvalidLength  string `json:"errorInvalidLength"`
	ErrorInvalidLetter  string `json:"errorInvalidLetter"`
}
