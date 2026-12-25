// This package deals with the lexical scanning.
package lexer

import (
	"errors"
	"strings"
	"unicode/utf8"
)

// keywords is a map from the keywords of the language to the kind of the keyword
var keywords = map[string]TokenKind{
	"ABORT":             TokenKindAbort,
	"ACTION":            TokenKindAction,
	"ADD":               TokenKindAdd,
	"AFTER":             TokenKindAfter,
	"ALL":               TokenKindAll,
	"ALTER":             TokenKindAlter,
	"ALWAYS":            TokenKindAlways,
	"ANALYZE":           TokenKindAnalyze,
	"AND":               TokenKindAnd,
	"AS":                TokenKindAs,
	"ASC":               TokenKindAsc,
	"ATTACH":            TokenKindAttach,
	"AUTOINCREMENT":     TokenKindAutoincrement,
	"BEFORE":            TokenKindBefore,
	"BEGIN":             TokenKindBegin,
	"BETWEEN":           TokenKindBetween,
	"BY":                TokenKindBy,
	"CASCADE":           TokenKindCascade,
	"CASE":              TokenKindCase,
	"CAST":              TokenKindCast,
	"CHECK":             TokenKindCheck,
	"COLLATE":           TokenKindCollate,
	"COLUMN":            TokenKindColumn,
	"COMMIT":            TokenKindCommit,
	"CONFLICT":          TokenKindConflict,
	"CONSTRAINT":        TokenKindConstraint,
	"CREATE":            TokenKindCreate,
	"CROSS":             TokenKindCross,
	"CURRENT":           TokenKindCurrent,
	"CURRENT_DATE":      TokenKindCurrentDate,
	"CURRENT_TIME":      TokenKindCurrentTime,
	"CURRENT_TIMESTAMP": TokenKindCurrentTimestamp,
	"DATABASE":          TokenKindDatabase,
	"DEFAULT":           TokenKindDefault,
	"DEFERRABLE":        TokenKindDeferrable,
	"DEFERRED":          TokenKindDeferred,
	"DELETE":            TokenKindDelete,
	"DESC":              TokenKindDesc,
	"DETACH":            TokenKindDetach,
	"DISTINCT":          TokenKindDistinct,
	"DO":                TokenKindDo,
	"DROP":              TokenKindDrop,
	"EACH":              TokenKindEach,
	"ELSE":              TokenKindElse,
	"END":               TokenKindEnd,
	"ESCAPE":            TokenKindEscape,
	"EXCEPT":            TokenKindExcept,
	"EXCLUDE":           TokenKindExclude,
	"EXCLUSIVE":         TokenKindExclusive,
	"EXISTS":            TokenKindExists,
	"EXPLAIN":           TokenKindExplain,
	"FAIL":              TokenKindFail,
	"FILTER":            TokenKindFilter,
	"FIRST":             TokenKindFirst,
	"FOLLOWING":         TokenKindFollowing,
	"FOR":               TokenKindFor,
	"FOREIGN":           TokenKindForeign,
	"FROM":              TokenKindFrom,
	"FULL":              TokenKindFull,
	"GENERATED":         TokenKindGenerated,
	"GLOB":              TokenKindGlob,
	"GROUP":             TokenKindGroup,
	"GROUPS":            TokenKindGroups,
	"HAVING":            TokenKindHaving,
	"IF":                TokenKindIf,
	"IGNORE":            TokenKindIgnore,
	"IMMEDIATE":         TokenKindImmediate,
	"IN":                TokenKindIn,
	"INDEX":             TokenKindIndex,
	"INDEXED":           TokenKindIndexed,
	"INITIALLY":         TokenKindInitially,
	"INNER":             TokenKindInner,
	"INSERT":            TokenKindInsert,
	"INSTEAD":           TokenKindInstead,
	"INTERSECT":         TokenKindIntersect,
	"INTO":              TokenKindInto,
	"IS":                TokenKindIs,
	"ISNULL":            TokenKindIsnull,
	"JOIN":              TokenKindJoin,
	"KEY":               TokenKindKey,
	"LAST":              TokenKindLast,
	"LEFT":              TokenKindLeft,
	"LIKE":              TokenKindLike,
	"LIMIT":             TokenKindLimit,
	"MATCH":             TokenKindMatch,
	"MATERIALIZED":      TokenKindMaterialized,
	"NATURAL":           TokenKindNatural,
	"NO":                TokenKindNo,
	"NOT":               TokenKindNot,
	"NOTHING":           TokenKindNothing,
	"NOTNULL":           TokenKindNotnull,
	"NULL":              TokenKindNull,
	"NULLS":             TokenKindNulls,
	"OF":                TokenKindOf,
	"OFFSET":            TokenKindOffset,
	"ON":                TokenKindOn,
	"OR":                TokenKindOr,
	"ORDER":             TokenKindOrder,
	"OTHERS":            TokenKindOthers,
	"OUTER":             TokenKindOuter,
	"OVER":              TokenKindOver,
	"PARTITION":         TokenKindPartition,
	"PLAN":              TokenKindPlan,
	"PRAGMA":            TokenKindPragma,
	"PRECEDING":         TokenKindPreceding,
	"PRIMARY":           TokenKindPrimary,
	"QUERY":             TokenKindQuery,
	"RAISE":             TokenKindRaise,
	"RANGE":             TokenKindRange,
	"RECURSIVE":         TokenKindRecursive,
	"REFERENCES":        TokenKindReferences,
	"REGEXP":            TokenKindRegexp,
	"REINDEX":           TokenKindReindex,
	"RELEASE":           TokenKindRelease,
	"RENAME":            TokenKindRename,
	"REPLACE":           TokenKindReplace,
	"RESTRICT":          TokenKindRestrict,
	"RETURNING":         TokenKindReturning,
	"RIGHT":             TokenKindRight,
	"ROLLBACK":          TokenKindRollback,
	"ROW":               TokenKindRow,
	"ROWID":             TokenKindRowId,
	"ROWS":              TokenKindRows,
	"SAVEPOINT":         TokenKindSavepoint,
	"SELECT":            TokenKindSelect,
	"SET":               TokenKindSet,
	"STORED":            TokenKindStored,
	"STRICT":            TokenKindStrict,
	"TABLE":             TokenKindTable,
	"TEMP":              TokenKindTemp,
	"TEMPORARY":         TokenKindTemporary,
	"THEN":              TokenKindThen,
	"TIES":              TokenKindTies,
	"TO":                TokenKindTo,
	"TRANSACTION":       TokenKindTransaction,
	"TRIGGER":           TokenKindTrigger,
	"UNBOUNDED":         TokenKindUnbounded,
	"UNION":             TokenKindUnion,
	"UNIQUE":            TokenKindUnique,
	"UPDATE":            TokenKindUpdate,
	"USING":             TokenKindUsing,
	"VACUUM":            TokenKindVacuum,
	"VALUES":            TokenKindValues,
	"VIEW":              TokenKindView,
	"VIRTUAL":           TokenKindVirtual,
	"WHEN":              TokenKindWhen,
	"WHERE":             TokenKindWhere,
	"WINDOW":            TokenKindWindow,
	"WITH":              TokenKindWith,
	"WITHOUT":           TokenKindWithout,
}

// Lexer is a lexical scanner
type Lexer struct {
	code string
	// the start and end, exclusive, of the last token lexeme, that is, code[start:end]
	start int
	end   int
}

// New creates a new Lexer that reads from code.
func New(code string) *Lexer {
	return &Lexer{code: code}
}

// Next returns the next token.
func (l *Lexer) Next() (tok *Token, err error) {
	defer func() {
		v := recover()
		if v != nil {
			err = v.(error)
		}
	}()

	if l.isEOF() {
		return NewToken("", TokenKindEOF), nil
	} else if l.hasPrefix("x'") || l.hasPrefix("X'") {
		return l.blob(), nil
	} else if l.isAlphabetic() || l.isAnyOf("`\"[") {
		return l.word(), nil
	} else if l.is('\'') {
		return l.string(), nil
	} else if l.isNumeric() {
		return l.numeric(), nil
	} else if l.is('.') && l.isNumericPos(1) {
		return l.numeric(), nil
	} else if l.hasPrefix("--") {
		return l.sqlComment(), nil
	} else if l.hasPrefix("/*") {
		return l.cComment(), nil
	} else if l.is('?') {
		return l.questionVariable(), nil
	} else if l.is(':') {
		return l.colonVariable(), nil
	} else if l.is('@') {
		return l.atVariable(), nil
	} else if l.is('$') {
		return l.dollarVariable(), nil
	} else if l.isAnyOf("-();+*/%=<>!,&~|.") {
		return l.operator(), nil
	} else if l.isWhiteSpace() {
		return l.whiteSpace(), nil
	} else {
		panic(errors.New("unexpected rune"))
	}
}

// blob scans a blob.
func (l *Lexer) blob() *Token {
	l.next()
	l.next()
	for l.isHex() {
		l.next()
	}
	if l.is('\'') {
		l.next()
		return NewToken(l.lexeme(), TokenKindBlob)
	}

	if l.isEOF() {
		return NewToken(l.lexeme(), TokenKindErrorUnexpectedEOF)
	}
	return NewToken(l.lexeme(), TokenKindErrorBlobNotHexadecimal)
}

// word scans a keyword or an identifier.
func (l *Lexer) word() *Token {
	if l.isAlphabetic() {
		for l.isAlphanumeric() || l.is('$') {
			l.next()
		}
		lexeme := l.lexeme()
		if kind, isKeyword := keywords[strings.ToUpper(lexeme)]; isKeyword {
			return NewToken(lexeme, kind)
		}
		return NewToken(lexeme, TokenKindIdentifier)
	}

	parse := func(end rune, pair bool) *Token {
		p := string(end) + string(end)

		l.next()
		for !l.isEOF() {
			if pair && l.hasPrefix(p) {
				l.next()
				l.next()
			} else if l.is(end) {
				break
			}
			l.next()
		}
		if l.is(end) {
			l.next()
			return NewToken(l.lexeme(), TokenKindIdentifier)
		}
		return NewToken(l.lexeme(), TokenKindErrorUnexpectedEOF)
	}

	if l.is('"') {
		return parse('"', true)
	} else if l.is('[') {
		return parse(']', false)
	} else { // l.is('`')
		return parse('`', true)
	}
}

// string scans a string.
func (l *Lexer) string() *Token {
	l.next()
	for !l.isEOF() {
		if l.hasPrefix("''") {
			l.next()
			l.next()
		} else if l.is('\'') {
			break
		}
		l.next()
	}
	if l.is('\'') {
		l.next()
		return NewToken(l.lexeme(), TokenKindString)
	}
	return NewToken(l.lexeme(), TokenKindErrorUnexpectedEOF)
}

// BUG: number starting with '0' causes a panic.
// numeric scans a numeric literal.
func (l *Lexer) numeric() *Token {
	if l.hasPrefix("0x") || l.hasPrefix("0X") {
		l.next()
		l.next()
		l.numericHexDigits()
		return NewToken(l.lexeme(), TokenKindNumeric)
	}

	if l.isNumeric() {
		l.numericDigits()

		if l.is('.') {
			l.next()
			if l.isNumeric() {
				l.numericDigits()
			}
		}

		if l.isAnyOf("eE") {
			l.numericExponentialPart()
		}

		return NewToken(l.lexeme(), TokenKindNumeric)
	}

	if l.is('.') {
		l.next()
		l.numericDigits()

		if l.isAnyOf("eE") {
			l.numericExponentialPart()
		}
	}

	return NewToken(l.lexeme(), TokenKindNumeric)
}

// numericDigits scans the part of a numeric literal where digits and underscores can apear.
func (l *Lexer) numericDigits() {
	var digit bool
	for {
		if l.isNumeric() {
			l.next()
			digit = true
		} else if digit && l.is('_') {
			l.next()
			digit = false
		} else {
			break
		}
	}
	if !digit {
		panic(errors.New("expecting a numeric digit"))
	}
}

// numericHexDigits scans the part of a hexadecimal numeric literal where hexadecimal digits and underscores can apear.
func (l *Lexer) numericHexDigits() {
	var digit bool
	for {
		if l.isHex() {
			l.next()
			digit = true
		} else if digit && l.is('_') {
			l.next()
			digit = false
		} else {
			break
		}
	}
	if !digit {
		panic(errors.New("expecting a hexadecimal digit"))
	}
}

// numericExponentialPart scans the exponential part of a numeric literal.
func (l *Lexer) numericExponentialPart() {
	l.next()
	if l.isAnyOf("-+") {
		l.next()
	}
	l.numericDigits()
}

// sqlComment scans a SQL-style comment.
func (l *Lexer) sqlComment() *Token {
	l.next() // -
	l.next() // -
	for !l.is('\n') && !l.isEOF() {
		l.next()
	}
	return NewToken(l.lexeme(), TokenKindSQLComment)
}

// cComment scans a C-style comment.
func (l *Lexer) cComment() *Token {
	l.next() // /
	l.next() // *
	for !l.isEOF() {
		if l.hasPrefix("*/") {
			l.next()
			l.next()
			break
		}
		l.next()
	}
	return NewToken(l.lexeme(), TokenKindCComment)
}

// questionVariable scans a question variable.
func (l *Lexer) questionVariable() *Token {
	l.next() // ?
	for l.isNumeric() {
		l.next()
	}
	return NewToken(l.lexeme(), TokenKindQuestionVariable)
}

// colonVariable scans a colon variable.
func (l *Lexer) colonVariable() *Token {
	l.next() // :
	l.parameterName()
	return NewToken(l.lexeme(), TokenKindColonVariable)
}

// atVariable scans an at variable.
func (l *Lexer) atVariable() *Token {
	l.next() // @
	l.parameterName()
	return NewToken(l.lexeme(), TokenKindAtVariable)
}

// dollarVariable scans a dollar variable.
func (l *Lexer) dollarVariable() *Token {
	l.next() // $
	l.parameterName()
	return NewToken(l.lexeme(), TokenKindDollarVariable)
}

func (l *Lexer) parameterName() {
	if l.isEOF() || !l.isAlphanumeric() && !l.is('$') {
		panic(errors.New("expecting a parameter name"))
	}
	for !l.isEOF() {
		if l.hasPrefix("::") {
			l.next()
			l.next()
		} else if l.isAlphanumeric() || l.is('$') {
			l.next()
		} else if l.is('(') {
			l.next()
			for !l.isEOF() && !l.is(')') {
				l.next()
			}
			if l.isEOF() {
				panic(errors.New("unexpected EOF"))
			}
			l.next()
			break
		} else {
			break
		}
	}
}

// operator scans an operator.
func (l *Lexer) operator() *Token {
	r, _ := l.next()
	var kind TokenKind
	switch r {
	case '-':
		if l.hasPrefix(">>") {
			kind = TokenKindMinusGreaterThanGreaterThan
			l.next()
			l.next()
		} else if l.is('>') {
			kind = TokenKindMinusGreaterThan
			l.next()
		} else {
			kind = TokenKindMinus
		}
	case '(':
		kind = TokenKindLeftParen
	case ')':
		kind = TokenKindRightParen
	case ';':
		kind = TokenKindSemicolon
	case '+':
		kind = TokenKindPlus
	case '*':
		kind = TokenKindAsterisk
	case '/':
		kind = TokenKindSlash
	case '%':
		kind = TokenKindPercent
	case ',':
		kind = TokenKindComma
	case '&':
		kind = TokenKindAmpersand
	case '~':
		kind = TokenKindTilde
	case '.':
		kind = TokenKindDot
	case '=':
		if l.is('=') {
			kind = TokenKindEqualEqual
			l.next()
		} else {
			kind = TokenKindEqual
		}
	case '<':
		if l.is('=') {
			kind = TokenKindLessThanOrEqual
			l.next()
		} else if l.is('<') {
			kind = TokenKindLessThanLessThan
			l.next()
		} else if l.is('>') {
			kind = TokenKindLessThanGreaterThan
			l.next()
		} else {
			kind = TokenKindLessThan
		}
	case '>':
		if l.is('=') {
			kind = TokenKindGreaterThanEqual
			l.next()
		} else if l.is('>') {
			kind = TokenKindGreaterThanGreaterThan
			l.next()
		} else {
			kind = TokenKindGreaterThan
		}
	case '!':
		if l.is('=') {
			kind = TokenKindExclamationEqual
			l.next()
		} else {
			panic(errors.New(`expecting "="`))
		}
	default: // l.is('|')
		if l.is('|') {
			kind = TokenKindPipePipe
			l.next()
		} else {
			kind = TokenKindPipe
		}
	}
	return NewToken(l.lexeme(), kind)
}

// whiteSpace scans white spaces.
func (l *Lexer) whiteSpace() *Token {
	for l.isWhiteSpace() {
		l.next()
	}
	return NewToken(l.lexeme(), TokenKindWhiteSpace)
}

func rangeString(start, end byte) string {
	var b strings.Builder
	for r := start; r <= end; r++ {
		b.WriteByte(r)
	}
	return b.String()
}

var (
	wsSet    = "\t\n\x0C\x0D "
	alphaSet = "_" + rangeString('a', 'z') + rangeString('A', 'Z')
	numSet   = rangeString('0', '9')
	hexSet   = numSet + rangeString('a', 'f') + rangeString('A', 'F')
)

// isWhiteSpace reports whether the next rune is white space (with respect to the SQLite SQL dialect).
func (l *Lexer) isWhiteSpace() bool {
	return l.isAnyOf(wsSet)
}

// isAlphabetic reports whether the next rune is alphabetic (with respect to the SQLite SQL dialect).
func (l *Lexer) isAlphabetic() bool {
	n, r := l.peek()
	return l.isAnyOf(alphaSet) || n > 0 && r > 0x7F
}

// isNumeric reports whether the next rune is numeric (with respect to the SQLite SQL dialect).
func (l *Lexer) isNumeric() bool {
	return l.isNumericPos(0)
}

func (l *Lexer) isNumericPos(p int) bool {
	return l.isAnyOfPos(numSet, p)
}

// isAlphanumeric reports whether the next rune is alphanumeric (with respect to the SQLite SQL dialect).
func (l *Lexer) isAlphanumeric() bool {
	return l.isAlphabetic() || l.isNumeric()
}

// isHex reports whether the next rune is hexadecimal (with respect to the SQLite SQL dialect).
func (l *Lexer) isHex() bool {
	return l.isAnyOf(hexSet)
}

func (l *Lexer) hasPrefix(p string) bool {
	return strings.HasPrefix(l.code[l.end:], p)
}

// isAnyOf reports whether set contains the next rune.
func (l *Lexer) isAnyOf(set string) bool {
	return l.isAnyOfPos(set, 0)
}

func (l *Lexer) isAnyOfPos(set string, p int) bool {
	r, n := l.peekPos(p)
	return n > 0 && strings.ContainsRune(set, r)
}

// is reports whether the next rune is equals to r.
func (l *Lexer) is(r rune) bool {
	p, n := l.peek()
	return n > 0 && p == r
}

// isEOF reports whether next will report EOF.
func (l *Lexer) isEOF() bool {
	_, n := l.peek()
	return n == 0
}

func (l *Lexer) next() (r rune, n int) {
	r, n = l.peek()
	l.end += n
	return
}

func (l *Lexer) peek() (r rune, n int) {
	return l.peekPos(0)
}

func (l *Lexer) peekPos(p int) (r rune, n int) {
	codePos := l.end
	for range p + 1 {
		r, n = utf8.DecodeRuneInString(l.code[codePos:])
		if r == utf8.RuneError && n == 1 {
			panic(errors.New("utf-8 encoding invalid"))
		}
		codePos += n
	}
	return
}

func (l *Lexer) lexeme() string {
	s := l.code[l.start:l.end]
	l.start = l.end
	return s
}
