package token

import (
	"fmt"
)

type Token struct {
	tokenType Type
	lexeme    string
	line      int
}

func NewToken(tokenType Type, lexeme string, line int) *Token {
	return &Token{
		tokenType: tokenType,
		lexeme:    lexeme,
		line:      line,
	}
}

func (t *Token) ToString() string {
	return fmt.Sprintf("(%s, '%s', %d)", t.tokenType, t.lexeme, t.line)
}
