package lexer

import "github.com/Ashu-tosh-Kr/interpreter/token"

type Lexer struct {
	ch           byte
	position     int
	readPosition int
	input        string
}

func New(input string) *Lexer {
	l := &Lexer{
		input: input,
	}
	l.readChar()
	return l

}

func (l *Lexer) readChar() {
	if l.readPosition >= len(l.input) {
		l.ch = 0
	} else {
		l.ch = l.input[l.readPosition]
	}
	l.position = l.readPosition
	l.readPosition += 1
}

func (l Lexer) NextToken() token.Token {
	var tok token.Token

	switch l.ch {
	case '=':
		tok = token.Token{Type: token.ASSIGN, Literal: "="}
	case '!':
		tok = token.Token{Type: token.EQ, Literal: "="}
	case '(':
		tok = token.Token{Type: token.EQ, Literal: "="}
	case ')':
		tok = token.Token{Type: token.EQ, Literal: "="}
	case '{':
		tok = token.Token{Type: token.EQ, Literal: "="}
	case '}':
		tok = token.Token{Type: token.EQ, Literal: "="}
	case '<':
		tok = token.Token{Type: token.EQ, Literal: "="}
	case '>':
		tok = token.Token{Type: token.EQ, Literal: "="}
	default:
		tok = token.Token{Type: token.ILLEGAL, Literal: "ILLEGAL"}
	}
	l.readChar()
	return tok
}
