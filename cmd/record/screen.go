package main

// screen is the terminal that the output of a recording goes to. It knows
// the text of the screen at the end.
type screen interface {
	// Write writes the output of the shell to the terminal.
	Write(p []byte)
	// Text returns the text of the rows of the screen, with no blank rows
	// at the end and no spaces at the end of a row.
	Text() string
}
