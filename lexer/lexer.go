package lexer

import "unicode"

type Token struct {
	Type  string
	Value string
}

type Lexer struct {
	input string
	pos   int
}

func New(input string) *Lexer {
	return &Lexer{input: input}
}

func (l *Lexer) Tokenize() []Token {

	var tokens []Token

	for l.pos < len(l.input) {

		ch := l.input[l.pos]

		if unicode.IsDigit(rune(ch)) {

			start := l.pos

			for l.pos < len(l.input) && unicode.IsDigit(rune(l.input[l.pos])) {
				l.pos++
			}

			tokens = append(tokens, Token{"NUMBER", l.input[start:l.pos]})
			continue
		}

		if unicode.IsLetter(rune(ch)) {

			start := l.pos

			for l.pos < len(l.input) && unicode.IsLetter(rune(l.input[l.pos])) {
				l.pos++
			}

			word := l.input[start:l.pos]

			if word == "print" {
				tokens = append(tokens, Token{"PRINT", word})
			}

			continue
		}

		if ch == '"' {

			l.pos++
			start := l.pos

			for l.pos < len(l.input) && l.input[l.pos] != '"' {
				l.pos++
			}

			value := l.input[start:l.pos]

			tokens = append(tokens, Token{"STRING", value})

			l.pos++
			continue
		}

		switch ch {

		case '+':
			tokens = append(tokens, Token{"PLUS", "+"})

		case '(':
			tokens = append(tokens, Token{"LPAREN", "("})

		case ')':
			tokens = append(tokens, Token{"RPAREN", ")"})

		}

		l.pos++
	}

	return tokens
}
