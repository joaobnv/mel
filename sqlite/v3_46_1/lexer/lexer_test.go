package lexer

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"text/tabwriter"
)

// TestLexer tests the lexer.
func TestLexer(t *testing.T) {
	errNumericDigit := errors.New("expecting a numeric digit")
	errHexDigit := errors.New("expecting a hexadecimal digit")
	errParameterName := errors.New("expecting a parameter name")
	errUnexpectedEOF := errors.New("unexpected EOF")
	errExpectingEqual := errors.New(`expecting "="`)
	errUnexpectedRune := errors.New("unexpected rune")
	errUTF8Encoding := errors.New("utf-8 encoding invalid")

	cases := []struct {
		code   string
		tokens []*Token
		err    error
	}{
		{code: "", tokens: parseTokens(`<EOF>`)},
		{code: "\t\n\x0C\x0D\x20", tokens: parseTokens(`<"\t\n\x0C\x0D\x20", WhiteSpace> <EOF>`)},
		{code: "abc ", tokens: parseTokens(`<"abc", Identifier> <" ", WhiteSpace> <EOF>`)},
		{code: "TABLE", tokens: parseTokens(`<"TABLE", Table> <EOF>`)},
		{code: "\"TABLE\"", tokens: parseTokens(`<"\"TABLE\"", Identifier> <EOF>`)},
		{code: "\"TAB\"\"LE\"", tokens: parseTokens(`<"\"TAB\"\"LE\"", Identifier> <EOF>`)},
		{code: "\"TABLE", tokens: parseTokens(`<"\"TABLE", ErrorUnexpectedEOF> <EOF>`)},
		{code: "[TABLE]", tokens: parseTokens(`<"[TABLE]", Identifier> <EOF>`)},
		{code: "[TABLE", tokens: parseTokens(`<"[TABLE", ErrorUnexpectedEOF> <EOF>`)},
		{code: "`TABLE`", tokens: parseTokens("<\"`TABLE`\", Identifier> <EOF>")},
		{code: "`TAB``LE`", tokens: parseTokens("<\"`TAB``LE`\", Identifier> <EOF>")},
		{code: "`TABLE", tokens: parseTokens("<\"`TABLE\", ErrorUnexpectedEOF> <EOF>")},
		{code: "'TABLE'", tokens: parseTokens("<\"'TABLE'\", String> <EOF>")},
		{code: "'TAB''LE'", tokens: parseTokens("<\"'TAB''LE'\", String> <EOF>")},
		{code: "X'CAFE'", tokens: parseTokens("<\"X'CAFE'\", Blob> <EOF>")},
		{code: "x'cafe'", tokens: parseTokens("<\"x'cafe'\", Blob> <EOF>")},
		{code: "x'cafe", tokens: parseTokens("<\"x'cafe\", ErrorUnexpectedEOF> <EOF>")},
		// the lexer doesn't care if the number of hexadecimal runes is even
		{code: "x'C0FEE'", tokens: parseTokens("<\"x'C0FEE'\", Blob> <EOF>")},
		{code: "x'CAR'", tokens: parseTokens("<\"x'CA\", ErrorBlobNotHexadecimal> <\"R\", Identifier> <\"'\", ErrorUnexpectedEOF> <EOF>")},
		{code: "1", tokens: parseTokens(`<"1", Numeric> <EOF>`)},
		{code: "1234", tokens: parseTokens(`<"1234", Numeric> <EOF>`)},
		{code: "1_2", tokens: parseTokens(`<"1_2", Numeric> <EOF>`)},
		{code: "_1_2", tokens: parseTokens(`<"_1_2", Identifier> <EOF>`)},
		{code: "1_2_", err: errNumericDigit},
		{code: "1.", tokens: parseTokens(`<"1.", Numeric> <EOF>`)},
		{code: "1234.", tokens: parseTokens(`<"1234.", Numeric> <EOF>`)},
		{code: "1_23_4.", tokens: parseTokens(`<"1_23_4.", Numeric> <EOF>`)},
		{code: "1.0", tokens: parseTokens(`<"1.0", Numeric> <EOF>`)},
		{code: "1.9_1", tokens: parseTokens(`<"1.9_1", Numeric> <EOF>`)},
		{code: "1.9E", err: errNumericDigit},
		{code: "1.9e", err: errNumericDigit},
		{code: "1.9EA", err: errNumericDigit},
		{code: "1.9E8", tokens: parseTokens(`<"1.9E8", Numeric> <EOF>`)},
		{code: "1.9e8_0", tokens: parseTokens(`<"1.9e8_0", Numeric> <EOF>`)},
		{code: "1.9E+8_0", tokens: parseTokens(`<"1.9E+8_0", Numeric> <EOF>`)},
		{code: "1.9e-00", tokens: parseTokens(`<"1.9e-00", Numeric> <EOF>`)},
		{code: "1.9E-", err: errNumericDigit},
		{code: "1.9e+", err: errNumericDigit},
		{code: "1.9e+A", err: errNumericDigit},
		{code: ".99", tokens: parseTokens(`<".99", Numeric> <EOF>`)},
		{code: ".9e+3", tokens: parseTokens(`<".9e+3", Numeric> <EOF>`)},
		{code: ".9_1e+3_2", tokens: parseTokens(`<".9_1e+3_2", Numeric> <EOF>`)},
		{code: "0X92A", tokens: parseTokens(`<"0X92A", Numeric> <EOF>`)},
		{code: "0x0_F", tokens: parseTokens(`<"0x0_F", Numeric> <EOF>`)},
		{code: "0x0_F_", err: errHexDigit},
		{code: "0x0_FQ", tokens: parseTokens(`<"0x0_F", Numeric> <"Q", Identifier> <EOF>`)},
		{code: "-- comment", tokens: parseTokens(`<"-- comment", SQLComment> <EOF>`)},
		{code: "-- comment\ntable", tokens: parseTokens(`<"-- comment", SQLComment> <"\n", WhiteSpace> <"table", Table> <EOF>`)},
		{code: "/**/", tokens: parseTokens(`<"/**/", CComment> <EOF>`)},
		{code: "/*****/ table", tokens: parseTokens(`<"/*****/", CComment> <" ", WhiteSpace> <"table", Table> <EOF>`)},
		{code: "/**", tokens: parseTokens(`<"/**", CComment> <EOF>`)},
		{code: "/* comment\n table", tokens: parseTokens(`<"/* comment\n table", CComment> <EOF>`)},
		{code: "/* comment*/ table", tokens: parseTokens(`<"/* comment*/", CComment> <" ", WhiteSpace> <"table", Table> <EOF>`)},
		{code: "/* comment* **/ table", tokens: parseTokens(`<"/* comment* **/", CComment> <" ", WhiteSpace> <"table", Table> <EOF>`)},
		{code: "?", tokens: parseTokens(`<"?", QuestionVariable> <EOF>`)},
		{code: "?0", tokens: parseTokens(`<"?0", QuestionVariable> <EOF>`)},
		{code: "?90", tokens: parseTokens(`<"?90", QuestionVariable> <EOF>`)},
		{code: "?75a", tokens: parseTokens(`<"?75", QuestionVariable> <"a", Identifier> <EOF>`)},
		{code: ":2", tokens: parseTokens(`<":2", ColonVariable> <EOF>`)},
		{code: ":table", tokens: parseTokens(`<":table", ColonVariable> <EOF>`)},
		{code: ":tab$le::(schema)", tokens: parseTokens(`<":tab$le::(schema)", ColonVariable> <EOF>`)},
		{code: ":_tab$20", tokens: parseTokens(`<":_tab$20", ColonVariable> <EOF>`)},
		{code: ":select *", tokens: parseTokens(`<":select", ColonVariable> <" ", WhiteSpace> <"*", Asterisk> <EOF>`)},
		{code: ":$", tokens: parseTokens(`<":$", ColonVariable> <EOF>`)},
		{code: ":", err: errParameterName},
		{code: ":?", err: errParameterName},
		{code: "@2", tokens: parseTokens(`<"@2", AtVariable> <EOF>`)},
		{code: "@table", tokens: parseTokens(`<"@table", AtVariable> <EOF>`)},
		{code: "@tab$le::(schema)", tokens: parseTokens(`<"@tab$le::(schema)", AtVariable> <EOF>`)},
		{code: "@_tab$20", tokens: parseTokens(`<"@_tab$20", AtVariable> <EOF>`)},
		{code: "@select *", tokens: parseTokens(`<"@select", AtVariable> <" ", WhiteSpace> <"*", Asterisk> <EOF>`)},
		{code: "@$", tokens: parseTokens(`<"@$", AtVariable> <EOF>`)},
		{code: "@", err: errParameterName},
		{code: "@?", err: errParameterName},
		{code: "$2", tokens: parseTokens(`<"$2", DollarVariable> <EOF>`)},
		{code: "$table", tokens: parseTokens(`<"$table", DollarVariable> <EOF>`)},
		{code: "$tab$le", tokens: parseTokens(`<"$tab$le", DollarVariable> <EOF>`)},
		{code: "$_tab$20", tokens: parseTokens(`<"$_tab$20", DollarVariable> <EOF>`)},
		{code: "$select *", tokens: parseTokens(`<"$select", DollarVariable> <" ", WhiteSpace> <"*", Asterisk> <EOF>`)},
		{code: "$$", tokens: parseTokens(`<"$$", DollarVariable> <EOF>`)},
		{code: "$", err: errParameterName},
		{code: "$?", err: errParameterName},
		{code: "$tab::le", tokens: parseTokens(`<"$tab::le", DollarVariable> <EOF>`)},
		{code: "$tab:le", tokens: parseTokens(`<"$tab", DollarVariable> <":le", ColonVariable> <EOF>`)},
		{code: "$tab::le::(variable)", tokens: parseTokens(`<"$tab::le::(variable)", DollarVariable> <EOF>`)},
		{code: "$tab::le::()", tokens: parseTokens(`<"$tab::le::()", DollarVariable> <EOF>`)},
		{code: "$tab::le::(variable", err: errUnexpectedEOF},
		{code: "$tab::le::(variable)(ok)",
			tokens: parseTokens(`<"$tab::le::(variable)", DollarVariable> <"(", LeftParen> <"ok", Identifier> <")", RightParen> <EOF>`)},
		{code: "-", tokens: parseTokens(`<"-", Minus> <EOF>`)},
		{code: "->", tokens: parseTokens(`<"->", MinusGreaterThan> <EOF>`)},
		{code: "->>", tokens: parseTokens(`<"->>", MinusGreaterThanGreaterThan> <EOF>`)},
		{code: "(", tokens: parseTokens(`<"(", LeftParen> <EOF>`)},
		{code: ")", tokens: parseTokens(`<")", RightParen> <EOF>`)},
		{code: ";", tokens: parseTokens(`<";", Semicolon> <EOF>`)},
		{code: "+", tokens: parseTokens(`<"+", Plus> <EOF>`)},
		{code: "*", tokens: parseTokens(`<"*", Asterisk> <EOF>`)},
		{code: "/", tokens: parseTokens(`<"/", Slash> <EOF>`)},
		{code: "/ * */",
			tokens: parseTokens(`<"/", Slash> <" ", WhiteSpace> <"*", Asterisk> <" ", WhiteSpace> <"*", Asterisk> <"/", Slash> <EOF>`)},
		{code: "%", tokens: parseTokens(`<"%", Percent> <EOF>`)},
		{code: "=", tokens: parseTokens(`<"=", Equal> <EOF>`)},
		{code: "==", tokens: parseTokens(`<"==", EqualEqual> <EOF>`)},
		{code: "<=", tokens: parseTokens(`<"<=", LessThanOrEqual> <EOF>`)},
		{code: "<>", tokens: parseTokens(`<"<>", LessThanGreaterThan> <EOF>`)},
		{code: "<<", tokens: parseTokens(`<"<<", LessThanLessThan> <EOF>`)},
		{code: "<", tokens: parseTokens(`<"<", LessThan> <EOF>`)},
		{code: ">=", tokens: parseTokens(`<">=", GreaterThanEqual> <EOF>`)},
		{code: ">>", tokens: parseTokens(`<">>", GreaterThanGreaterThan> <EOF>`)},
		{code: ">", tokens: parseTokens(`<">", GreaterThan> <EOF>`)},
		{code: "!=", tokens: parseTokens(`<"!=", ExclamationEqual> <EOF>`)},
		{code: "!", err: errExpectingEqual},
		{code: "!a", err: errExpectingEqual},
		{code: ",", tokens: parseTokens(`<",", Comma> <EOF>`)},
		{code: "&", tokens: parseTokens(`<"&", Ampersand> <EOF>`)},
		{code: "~", tokens: parseTokens(`<"~", Tilde> <EOF>`)},
		{code: "|", tokens: parseTokens(`<"|", Pipe> <EOF>`)},
		{code: "||", tokens: parseTokens(`<"||", PipePipe> <EOF>`)},
		{code: ".", tokens: parseTokens(`<".", Dot> <EOF>`)},
		{code: "\x00", err: errUnexpectedRune},
		{code: "^", err: errUnexpectedRune},
		{code: string([]byte{0xFF, 0xFF, 0xFF, 0xFF}), err: errUTF8Encoding},
	}

	for i, c := range cases {
		t.Run(strconv.Itoa(i), func(t *testing.T) {
			l := New(c.code)

			var scanned []*Token
			for {
				tok, err := l.Next()
				if err != nil {
					if c.err == nil {
						t.Fatalf("%q: got error %q, want nil", c.code, err.Error())
					} else if err.Error() != c.err.Error() {
						t.Fatalf("%q: got error %q, want %q", c.code, err.Error(), c.err.Error())
					}
					return
				}
				scanned = append(scanned, tok)
				if tok.Kind == TokenKindEOF {
					break
				}
			}

			equals := slices.EqualFunc(c.tokens, scanned, func(a, b *Token) bool {
				return a.Kind == b.Kind && a.Lexeme == b.Lexeme
			})

			if !equals {
				t.Errorf("code=\"%s\": tokens differ", c.code)
				var b strings.Builder
				printTokens(&b, c.tokens, scanned)
				t.Log(b.String())
			}
		})
	}
}

// printTokens writes the tokens to b in tabular form.
func printTokens(b *strings.Builder, expected, scanned []*Token) {
	// we use a strings.Builder because it dont returns errors like the more general io.Writer.
	tw := tabwriter.NewWriter(b, 1, 1, 1, ' ', 0)
	defer tw.Flush()
	fmt.Fprintln(tw, "\nexpected\tscanned")
	for i := range expected {
		fmt.Fprintf(tw, "%s\t", expected[i])
		if i < len(scanned) {
			fmt.Fprintf(tw, "%s\n", scanned[i])
		} else {
			fmt.Fprintln(tw)
		}
	}
	for i := len(expected); i < len(scanned); i++ {
		fmt.Fprintf(tw, "\t%s\n", scanned[i])
	}
}

// parseTokens unmarshalls tokens from code.
func parseTokens(code string) (result []*Token) {
	re := regexp.MustCompile(`<(?:("(?:[^\\]|\\"|\\[^"])*?"),\s?)?([a-zA-Z]+)>`)
	matches := re.FindAllStringSubmatch(code, -1)
	for i := range matches {
		kind, ok := kinds[matches[i][2]]
		if !ok {
			panic(fmt.Errorf("kind not exported by package token: %s", matches[i][2]))
		}

		var lexeme string
		var err error
		if matches[i][1] != "" {
			lexeme, err = strconv.Unquote(matches[i][1])
			if err != nil {
				panic(err)
			}
		}

		result = append(result, NewToken(lexeme, kind))
	}
	return
}

// kinds is a map string representations of token kind and the corresponding kind. It contains only kinds
// exported by the package
var kinds = map[string]TokenKind{
	"Abort":                       TokenKindAbort,
	"Action":                      TokenKindAction,
	"Add":                         TokenKindAdd,
	"After":                       TokenKindAfter,
	"All":                         TokenKindAll,
	"Alter":                       TokenKindAlter,
	"Always":                      TokenKindAlways,
	"Analyze":                     TokenKindAnalyze,
	"And":                         TokenKindAnd,
	"As":                          TokenKindAs,
	"Asc":                         TokenKindAsc,
	"Attach":                      TokenKindAttach,
	"Autoincrement":               TokenKindAutoincrement,
	"Before":                      TokenKindBefore,
	"Begin":                       TokenKindBegin,
	"Between":                     TokenKindBetween,
	"By":                          TokenKindBy,
	"Cascade":                     TokenKindCascade,
	"Case":                        TokenKindCase,
	"Cast":                        TokenKindCast,
	"Check":                       TokenKindCheck,
	"Collate":                     TokenKindCollate,
	"Column":                      TokenKindColumn,
	"Commit":                      TokenKindCommit,
	"Conflict":                    TokenKindConflict,
	"Constraint":                  TokenKindConstraint,
	"Create":                      TokenKindCreate,
	"Cross":                       TokenKindCross,
	"Current":                     TokenKindCurrent,
	"CurrentDate":                 TokenKindCurrentDate,
	"CurrentTime":                 TokenKindCurrentTime,
	"CurrentTimestamp":            TokenKindCurrentTimestamp,
	"Database":                    TokenKindDatabase,
	"Default":                     TokenKindDefault,
	"Deferrable":                  TokenKindDeferrable,
	"Deferred":                    TokenKindDeferred,
	"Delete":                      TokenKindDelete,
	"Desc":                        TokenKindDesc,
	"Detach":                      TokenKindDetach,
	"Distinct":                    TokenKindDistinct,
	"Do":                          TokenKindDo,
	"Drop":                        TokenKindDrop,
	"Each":                        TokenKindEach,
	"Else":                        TokenKindElse,
	"End":                         TokenKindEnd,
	"Escape":                      TokenKindEscape,
	"Except":                      TokenKindExcept,
	"Exclude":                     TokenKindExclude,
	"Exclusive":                   TokenKindExclusive,
	"Exists":                      TokenKindExists,
	"Explain":                     TokenKindExplain,
	"Fail":                        TokenKindFail,
	"Filter":                      TokenKindFilter,
	"First":                       TokenKindFirst,
	"Following":                   TokenKindFollowing,
	"For":                         TokenKindFor,
	"Foreign":                     TokenKindForeign,
	"From":                        TokenKindFrom,
	"Full":                        TokenKindFull,
	"Generated":                   TokenKindGenerated,
	"Glob":                        TokenKindGlob,
	"Group":                       TokenKindGroup,
	"Groups":                      TokenKindGroups,
	"Having":                      TokenKindHaving,
	"If":                          TokenKindIf,
	"Ignore":                      TokenKindIgnore,
	"Immediate":                   TokenKindImmediate,
	"In":                          TokenKindIn,
	"Index":                       TokenKindIndex,
	"Indexed":                     TokenKindIndexed,
	"Initially":                   TokenKindInitially,
	"Inner":                       TokenKindInner,
	"Insert":                      TokenKindInsert,
	"Instead":                     TokenKindInstead,
	"Intersect":                   TokenKindIntersect,
	"Into":                        TokenKindInto,
	"Is":                          TokenKindIs,
	"Isnull":                      TokenKindIsnull,
	"Join":                        TokenKindJoin,
	"Key":                         TokenKindKey,
	"Last":                        TokenKindLast,
	"Left":                        TokenKindLeft,
	"Like":                        TokenKindLike,
	"Limit":                       TokenKindLimit,
	"Match":                       TokenKindMatch,
	"Materialized":                TokenKindMaterialized,
	"Natural":                     TokenKindNatural,
	"No":                          TokenKindNo,
	"Not":                         TokenKindNot,
	"Nothing":                     TokenKindNothing,
	"Notnull":                     TokenKindNotnull,
	"Null":                        TokenKindNull,
	"Nulls":                       TokenKindNulls,
	"Of":                          TokenKindOf,
	"Offset":                      TokenKindOffset,
	"On":                          TokenKindOn,
	"Or":                          TokenKindOr,
	"Order":                       TokenKindOrder,
	"Others":                      TokenKindOthers,
	"Outer":                       TokenKindOuter,
	"Over":                        TokenKindOver,
	"Partition":                   TokenKindPartition,
	"Plan":                        TokenKindPlan,
	"Pragma":                      TokenKindPragma,
	"Preceding":                   TokenKindPreceding,
	"Primary":                     TokenKindPrimary,
	"Query":                       TokenKindQuery,
	"Raise":                       TokenKindRaise,
	"Range":                       TokenKindRange,
	"Recursive":                   TokenKindRecursive,
	"References":                  TokenKindReferences,
	"Regexp":                      TokenKindRegexp,
	"Reindex":                     TokenKindReindex,
	"Release":                     TokenKindRelease,
	"Rename":                      TokenKindRename,
	"Replace":                     TokenKindReplace,
	"Restrict":                    TokenKindRestrict,
	"Returning":                   TokenKindReturning,
	"Right":                       TokenKindRight,
	"Rollback":                    TokenKindRollback,
	"Row":                         TokenKindRow,
	"Rows":                        TokenKindRows,
	"Savepoint":                   TokenKindSavepoint,
	"Select":                      TokenKindSelect,
	"Set":                         TokenKindSet,
	"Table":                       TokenKindTable,
	"Temp":                        TokenKindTemp,
	"Temporary":                   TokenKindTemporary,
	"Then":                        TokenKindThen,
	"Ties":                        TokenKindTies,
	"To":                          TokenKindTo,
	"Transaction":                 TokenKindTransaction,
	"Trigger":                     TokenKindTrigger,
	"Unbounded":                   TokenKindUnbounded,
	"Union":                       TokenKindUnion,
	"Unique":                      TokenKindUnique,
	"Update":                      TokenKindUpdate,
	"Using":                       TokenKindUsing,
	"Vacuum":                      TokenKindVacuum,
	"Values":                      TokenKindValues,
	"View":                        TokenKindView,
	"Virtual":                     TokenKindVirtual,
	"When":                        TokenKindWhen,
	"Where":                       TokenKindWhere,
	"Window":                      TokenKindWindow,
	"With":                        TokenKindWith,
	"Without":                     TokenKindWithout,
	"Identifier":                  TokenKindIdentifier,
	"String":                      TokenKindString,
	"Blob":                        TokenKindBlob,
	"Numeric":                     TokenKindNumeric,
	"SQLComment":                  TokenKindSQLComment,
	"CComment":                    TokenKindCComment,
	"QuestionVariable":            TokenKindQuestionVariable,
	"ColonVariable":               TokenKindColonVariable,
	"AtVariable":                  TokenKindAtVariable,
	"DollarVariable":              TokenKindDollarVariable,
	"Minus":                       TokenKindMinus,
	"MinusGreaterThan":            TokenKindMinusGreaterThan,
	"MinusGreaterThanGreaterThan": TokenKindMinusGreaterThanGreaterThan,
	"LeftParen":                   TokenKindLeftParen,
	"RightParen":                  TokenKindRightParen,
	"Semicolon":                   TokenKindSemicolon,
	"Plus":                        TokenKindPlus,
	"Asterisk":                    TokenKindAsterisk,
	"Slash":                       TokenKindSlash,
	"Percent":                     TokenKindPercent,
	"Equal":                       TokenKindEqual,
	"EqualEqual":                  TokenKindEqualEqual,
	"LessThanOrEqual":             TokenKindLessThanOrEqual,
	"LessThanGreaterThan":         TokenKindLessThanGreaterThan,
	"LessThanLessThan":            TokenKindLessThanLessThan,
	"LessThan":                    TokenKindLessThan,
	"GreaterThanEqual":            TokenKindGreaterThanEqual,
	"GreaterThanGreaterThan":      TokenKindGreaterThanGreaterThan,
	"GreaterThan":                 TokenKindGreaterThan,
	"ExclamationEqual":            TokenKindExclamationEqual,
	"Comma":                       TokenKindComma,
	"Ampersand":                   TokenKindAmpersand,
	"Tilde":                       TokenKindTilde,
	"Pipe":                        TokenKindPipe,
	"PipePipe":                    TokenKindPipePipe,
	"Dot":                         TokenKindDot,
	"WhiteSpace":                  TokenKindWhiteSpace,
	"ErrorUnexpectedEOF":          TokenKindErrorUnexpectedEOF,
	"ErrorBlobNotHexadecimal":     TokenKindErrorBlobNotHexadecimal,
	"ErrorInvalidCharacter":       TokenKindErrorInvalidCharacter,
	"ErrorInvalidCharacterAfter":  TokenKindErrorInvalidCharacterAfter,
	"EOF":                         TokenKindEOF,
}
