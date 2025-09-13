package lexer

import (
	"gocompiler/token"
	"unicode"
	"unicode/utf8"
)

type Lexer struct {
	tokens       []*token.Token
	source       string
	characters   []rune
	sourceLength int
	start        int
	curr         int
	line         int
}

func NewLexer(source string) *Lexer {
	return &Lexer{
		source:       source,
		characters:   []rune(source),
		sourceLength: utf8.RuneCountInString(source),
	}
}

func (l *Lexer) Tokenize() []*token.Token {
	for l.curr < l.sourceLength {
		l.start = l.curr
		ch := l.advance()
		l.checkAndAddToken(ch)
	}

	return l.tokens
}

func (l *Lexer) checkAndAddToken(ch rune) {
	switch {
	case unicode.IsDigit(ch):
		l.handleNumber()
	case unicode.IsLetter(ch) || ch == '_':
		l.handleIdentifier()

	// Check for specific character
	default:
		switch ch {
		case '\n':
			l.line++
		case '(':
			l.addToken(token.TokLParen)
		case ')':
			l.addToken(token.TokRParen)
		case '{':
			l.addToken(token.TokLCurly)
		case '}':
			l.addToken(token.TokRCurly)
		case '[':
			l.addToken(token.TokLSquar)
		case ']':
			l.addToken(token.TokRSquar)
		case '.':
			l.addToken(token.TokDot)
		case ',':
			l.addToken(token.TokComma)
		case '+':
			l.addToken(token.TokPlus)
		case '-':
			if l.nextMatch('-') {
				for !l.isLineEnd(l.peek()) {
					l.advance()
				}
			} else {
				l.addToken(token.TokMinus)
			}
		case '*':
			l.addToken(token.TokStar)
		case '^':
			l.addToken(token.TokCaret)
		case '/':
			l.addToken(token.TokSlash)
		case ';':
			l.addToken(token.TokSemicolon)
		case '?':
			l.addToken(token.TokQuestion)
		case '%':
			l.addToken(token.TokMod)
		case '=':
			if l.nextMatch('=') {
				l.addToken(token.TokEQ)
			}
		case '~':
			if l.nextMatch('=') {
				l.addToken(token.TokNE)
			} else {
				l.addToken(token.TokNot)
			}
		case '<':
			if l.nextMatch('=') {
				l.addToken(token.TokLE)
			} else {
				l.addToken(token.TokLT)
			}
		case '>':
			if l.nextMatch('=') {
				l.addToken(token.TokGE)
			} else {
				l.addToken(token.TokGT)
			}
		case ':':
			if l.nextMatch('=') {
				l.addToken(token.TokAssign)
			} else {
				l.addToken(token.TokColon)
			}
		case '\'':
			fallthrough
		case '"':
			l.handleString(ch)
		}
	}
}
