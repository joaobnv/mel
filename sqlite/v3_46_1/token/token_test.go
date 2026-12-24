package token

import (
	"fmt"
	"testing"
)

func TestToken(t *testing.T) {
	tok := New([]byte("."), KindDot)
	expected := `<".", Dot>`
	if expected != tok.String() {
		fmt.Printf("expected %q, got %q", expected, tok.String())
		t.Fail()
	}

	tok = New(nil, Kind(-1))
	expected = "<-1>"
	if expected != tok.String() {
		fmt.Printf("expected %q, got %q", expected, tok.String())
		t.Fail()
	}
}

func TestIsKeyword(t *testing.T) {
	cases := []struct {
		in   Kind
		want bool
	}{
		{in: KindAbort, want: true}, {in: KindWithout, want: true},
		{in: KindCascade, want: true}, {in: KindIdentifier, want: false},
		{in: Kind(-1), want: false},
	}

	for _, c := range cases {
		got := c.in.IsKeyword()
		if got != c.want {
			t.Errorf("%s.IsKeyword() = %t, want %t", c.in, got, c.want)
		}
	}
}
