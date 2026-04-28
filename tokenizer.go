package main

type Tokenizer struct {
	reader *Reader
}

func NewTokenizer(input string) *Tokenizer {
	return &Tokenizer{
		reader: NewReader(input),
	}
}

// Skip whitespace
func (t *Tokenizer) skipWhitespace() {

	for t.reader.current() == ' ' || t.reader.current() == '\n' || t.reader.current() == '\t' {
		t.reader.advance()
	}
}

// helper letters
func isLetter(ch byte) bool {
	return (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z')
}

// helper digits
func isDigit(ch byte) bool {
	return ch >= '0' && ch <= '9'
}

// read identifier
func (t *Tokenizer) readIdentifier() string {
	word := ""

	for isLetter(t.reader.current()) {
		word += string(t.reader.current())
		t.reader.advance()
	}

	return word
}

// read number
func (t *Tokenizer) readNumber() string {
	num := ""

	for isDigit(t.reader.current()) {
		num += string(t.reader.current())
		t.reader.advance()
	}

	return num
}

// Read string
func (t *Tokenizer) readString() string {
	//skip opening quote
	t.reader.advance()

	value := ""

	for t.reader.current() != '"' && !t.reader.atEnd() {
		value += string(t.reader.current())
		t.reader.advance()
	}

	//skip closing quote
	t.reader.advance()

	return value
}

// keyword check
func lookup(word string) string {
	if word == "let" {
		return LET
	}

	return IDENTIFIER
}

// NextToken()
func (t *Tokenizer) NextToken() Token {
	t.skipWhitespace()

	ch := t.reader.current()

	if t.reader.atEnd() {
		return Token{
			Type: EOF,
		}
	}

	if isLetter(ch) {
		word := t.readIdentifier()

		return Token{
			Type:    lookup(word),
			Literal: word,
		}
	}

	if isDigit(ch) {
		num := t.readNumber()

		return Token{
			Type:    NUMBER,
			Literal: num,
		}
	}

	switch ch {
	case '=':
		t.reader.advance()

		return Token{
			Type:    EQUALS,
			Literal: "=",
		}

	case ';':
		t.reader.advance()

		return Token{
			Type:    SEMICOLON,
			Literal: ";",
		}

	case '"':
		return Token{
			Type:    STRING,
			Literal: t.readString(),
		}
	}

	t.reader.advance()

	return Token{
		Type:    ILLEGAL,
		Literal: string(ch),
	}
}
