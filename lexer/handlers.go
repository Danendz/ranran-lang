package lexer

import (
	"gocompiler/token"
	"unicode"
)

func (l *Lexer) handleNumber() {
	for unicode.IsDigit(l.peek()) {
		l.advance()
	}

	if l.peek() == '.' && unicode.IsDigit(l.lookahead(1)) {
		l.advance()
		for unicode.IsDigit(l.peek()) {
			l.advance()
		}
		l.addToken(token.TokFloat)
	} else {
		l.addToken(token.TokInteger)
	}
}

func (l *Lexer) handleString(quoteCh rune) {
	for l.peek() != quoteCh && l.peek() != '\000' {
		l.advance()
	}

	if l.peek() != quoteCh {
		l.throwSyntaxError("Unterminated string")
	}

	if l.peek() == quoteCh {
		l.addToken(token.TokString)
		l.advance()
	}
}

func (l *Lexer) handleIdentifier() {
	for l.peek() == '_' || unicode.IsLetter(l.peek()) || unicode.IsDigit(l.peek()) {
		l.advance()
	}

	tokType := token.TokIdentifier
	switch l.source[l.start:l.curr] {
	case "if":
		tokType = token.TokIf
	case "else":
		tokType = token.TokElse
	case "then":
		tokType = token.TokThen
	case "true":
		tokType = token.TokTrue
	case "false":
		tokType = token.TokFalse
	case "and":
		tokType = token.TokAnd
	case "or":
		tokType = token.TokOr
	case "while":
		tokType = token.TokWhile
	case "do":
		tokType = token.TokDo
	case "for":
		tokType = token.TokFor
	case "func":
		tokType = token.TokFunc
	case "null":
		tokType = token.TokNull
	case "end":
		tokType = token.TokEnd
	case "print":
		tokType = token.TokPrint
	case "println":
		tokType = token.TokPrintln
	case "return":
		tokType = token.TokRet
	}

	l.addToken(tokType)
}
