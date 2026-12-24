package lexer

import (
	"fmt"
	"testing"
)

func TestToken(t *testing.T) {
	tok := NewToken(".", TokenKindDot)
	expected := `<".", Dot>`
	if expected != tok.String() {
		fmt.Printf("expected %q, got %q", expected, tok.String())
		t.Fail()
	}

	tok = NewToken("", TokenKind(-1))
	expected = "<-1>"
	if expected != tok.String() {
		fmt.Printf("expected %q, got %q", expected, tok.String())
		t.Fail()
	}
}

func TestIsKeyword(t *testing.T) {
	cases := []struct {
		in   TokenKind
		want bool
	}{
		{in: TokenKindAbort, want: true}, {in: TokenKindWithout, want: true},
		{in: TokenKindCascade, want: true}, {in: TokenKindIdentifier, want: false},
		{in: TokenKind(-1), want: false},
	}

	for _, c := range cases {
		got := c.in.IsKeyword()
		if got != c.want {
			t.Errorf("%s.IsKeyword() = %t, want %t", c.in, got, c.want)
		}
	}
}
