// This package deals with tokens.
package token

import (
	"strconv"
	"strings"
)

// Token is a token from the code.
type Token struct {
	Lexeme string
	Kind   Kind
}

// New creates a Token.
func New(lexeme string, kind Kind) *Token {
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
