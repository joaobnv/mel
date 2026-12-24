package parser

import (
	"fmt"
	"slices"
	"testing"

	"github.com/joaobnv/mel/sqlite/v3_46_1/lexer"
)

func TestParseTree(t *testing.T) {
	tr := newNonTerminal(treeKindSQLStatement)
	if !tr.isNonTerminal() {
		t.Error("is not a non terminal")
	}
	tr.addChild(newNonTerminal(treeKindAlterTable))
	tr.addChild(newTerminal(treeKindToken, lexer.NewToken("SELECT", lexer.TokenKindSelect)))

	if tr.kind != treeKindSQLStatement {
		t.Logf("tr.Kind = %s, want %s", tr.kind, treeKindSQLStatement)
		t.Fail()
	}

	if len(tr.children) != 2 {
		fmt.Printf("want 2 children, got %d", len(tr.children))
		t.Fail()
	}

	if tr.children[0].kind != treeKindAlterTable {
		fmt.Printf("want %s, got %s", treeKindAlterTable, tr.children[0].kind)
		t.Fail()
	}
	if tr.children[1].kind != treeKindToken {
		fmt.Printf("want %s, got %s", treeKindToken, tr.children[1].kind)
		t.Fail()
	}
	if !tr.children[1].isTerminal() {
		t.Error("is not a terminal")
	}
	if string(tr.children[1].tok.Lexeme) != "SELECT" {
		fmt.Printf("want %q, got %q", "SELECT", string(tr.children[1].tok.Lexeme))
		t.Fail()
	}
}

func TestTreeKindString(t *testing.T) {
	cases := []struct {
		k   treeKind
		str string
	}{
		{treeKindAdd, "Add"}, {treeKindDivide, "Divide"}, {treeKindFunctionName, "FunctionName"},
		{treeKindParenExpression, "ParenExpression"}, {treeKindTableOrIndexName, "TableOrIndexName"},
		{treeKindTypeName, "TypeName"}, {treeKindUpsertClause, "UpsertClause"}, {treeKindWindowName, "WindowName"},
		{treeKindWithClause, "WithClause"}, {-1, "-1"},
	}

	for _, c := range cases {
		if c.k.String() != c.str {
			t.Errorf("want %s, got %s", c.str, c.k)
		}
	}
}

func TestTreeKindStringsIsSorted(t *testing.T) {
	if !slices.IsSorted(kindStrings) {
		t.Error("kindStrings isn't sorted")
		for i := range kindStrings[:len(kindStrings)-1] {
			if kindStrings[i] > kindStrings[i+1] {
				t.Logf("%q > %q", kindStrings[i], kindStrings[i+1])
				break
			}
		}
	}
}

func TestAddChildInTerminal(t *testing.T) {
	checkPanic := func(t *testing.T) {
		want := "a terminal cannot have children"
		switch v := recover(); v := v.(type) {
		case error:
			if v.Error() != want {
				t.Fatalf("got msg %q, want %q", v.Error(), want)
			}
		default:
			t.Fatalf("panic(%T)", v)
		}
	}
	defer checkPanic(t)

	term := newTerminal(treeKindToken, lexer.NewToken("SELECT", lexer.TokenKindSelect))
	term.addChild(newNonTerminal(treeKindSQLStatement))
}

func (t *tree) isNonTerminal() bool {
	return t.tok == nil
}
