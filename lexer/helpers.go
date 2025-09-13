package lexer

import (
	"gocompiler/token"
	"log"
)

func (l *Lexer) addToken(tokenType token.Type) {
	l.tokens = append(l.tokens, token.NewToken(tokenType, l.source[l.start:l.curr], l.line))
}

func (l *Lexer) advance() rune {
	if l.curr >= l.sourceLength {
		return '\000'
	}

	ch := l.characters[l.curr]
	l.curr++
	return ch
}

func (l *Lexer) peek() rune {
	if l.curr >= l.sourceLength {
		return '\000'
	}

	return l.characters[l.curr]
}

func (l *Lexer) lookahead(n int) rune {
	if l.curr+n >= l.sourceLength {
		return '\000'
	}

	return l.characters[l.curr+n]
}

func (l *Lexer) nextMatch(expected rune) bool {
	if l.curr >= l.sourceLength {
		return false
	}

	if l.characters[l.curr] != expected {
		return false
	}

	l.curr++
	return true
}

func (l *Lexer) isLineEnd(ch rune) bool {
	return ch == '\n' || ch == '\000'
}

func (l *Lexer) throwSyntaxError(message string) {
	log.Fatalf("[Line %d] %s", l.line+1, message)
}
