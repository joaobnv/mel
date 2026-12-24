package lexer

import (
	"strconv"
	"strings"
)

// Token is a token from the code.
type Token struct {
	Lexeme string
	Kind   TokenKind
}

// NewToken creates a Token.
func NewToken(lexeme string, kind TokenKind) *Token {
	return &Token{Lexeme: lexeme, Kind: kind}
}

// String returns a string representation of t.
func (t *Token) String() string {
	var b strings.Builder
	b.WriteRune('<')
	if t.Lexeme != "" {
		b.WriteString(strconv.Quote(t.Lexeme))
		b.WriteString(", ")
	}
	b.WriteString(t.Kind.String())
	b.WriteRune('>')
	return b.String()
}
