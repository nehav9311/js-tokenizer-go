package main

type Token struct {
	Type    string
	Literal string
}

const (
	LET        = "LET"
	IDENTIFIER = "IDENTIFIER"
	NUMBER     = "NUMBER"
	STRING     = "STRING"
	EQUALS     = "EQUALS"
	SEMICOLON  = "SEMICOLON"
	EOF        = "EOF"
	ILLEGAL    = "ILLEGAL"
)
