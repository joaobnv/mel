// This package deals with the lexical scanning.
package lexer

import (
	"errors"
	"strings"
	"unicode"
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
	// r is the reader that the lexer uses for reading the runes from the code.
	r *reader
}

// New creates a new Lexer that reads from code.
func New(code []byte) *Lexer {
	return &Lexer{r: newReader(code)}
}

// Next returns the next
func (l *Lexer) Next() *Token {
	rs, _ := l.r.peekNRunes(2)
	if len(rs) == 0 {
		return NewToken("", TokenKindEOF)
	}

	if len(rs) == 2 && (rs[0] == 'x' || rs[0] == 'X') && rs[1] == '\'' {
		return l.blob()
	} else if unicode.IsLetter(rs[0]) || strings.ContainsRune("_`\"[", rs[0]) {
		return l.word()
	} else if rs[0] == '\'' {
		return l.string()
	} else if l.isNumeric(rs[0]) {
		return l.numeric()
	} else if len(rs) == 2 && rs[0] == '.' && l.isNumeric(rs[1]) {
		return l.numeric()
	} else if len(rs) == 2 && rs[0] == '-' && rs[1] == '-' {
		return l.sqlComment()
	} else if len(rs) == 2 && rs[0] == '/' && rs[1] == '*' {
		return l.cComment()
	} else if rs[0] == '?' {
		return l.questionVariable()
	} else if rs[0] == ':' {
		return l.colonVariable()
	} else if rs[0] == '@' {
		return l.atVariable()
	} else if rs[0] == '$' {
		return l.dollarVariable()
	} else if strings.ContainsRune("-();+*/%=<>!,&~|.", rs[0]) {
		return l.operator()
	} else if l.isWhiteSpace(rs[0]) {
		return l.whiteSpace()
	} else {
		return l.invalidCharacter()
	}
}

// blob scans a blob.
func (l *Lexer) blob() *Token {
	var (
		eof bool
		r   rune
	)
	offsetStart := l.r.getOffset()
	l.r.readRune()
	l.r.readRune()
	for r, eof = l.r.readRune(); !eof; r, eof = l.r.readRune() {
		if r == '\'' {
			break
		}
		if !l.isHexadecimal(r) {
			return NewToken(l.r.slice(offsetStart, l.r.getOffset()), TokenKindErrorBlobNotHexadecimal)
		}
	}
	lexeme := l.r.slice(offsetStart, l.r.getOffset())
	if eof {
		return NewToken(lexeme, TokenKindErrorUnexpectedEOF)
	}
	return NewToken(lexeme, TokenKindBlob)
}

// word scans a keyword or an identifier.
func (l *Lexer) word() *Token {
	offsetStart := l.r.getOffset()
	r, _ := l.r.readRune()
	if l.isAlphabetic(r) {
		var eof bool
		for r, eof = l.r.readRune(); !eof; r, eof = l.r.readRune() {
			if !l.isAlphanumeric(r) && r != '$' {
				break
			}
		}
		if !eof {
			l.r.unreadRune()
		}
		lexeme := l.r.slice(offsetStart, l.r.getOffset())
		if kind, isKeyword := keywords[strings.ToUpper(string(lexeme))]; isKeyword {
			return NewToken(lexeme, kind)
		}
		return NewToken(lexeme, TokenKindIdentifier)
	} else if r == '"' {
		var eof bool
		for r, eof = l.r.readRune(); !eof; r, eof = l.r.readRune() {
			if r == '"' {
				if pr, peof := l.r.peekRune(); peof || pr != '"' {
					break
				}
				l.r.readRune()
			}
		}
		lexeme := l.r.slice(offsetStart, l.r.getOffset())
		if eof {
			return NewToken(lexeme, TokenKindErrorUnexpectedEOF)
		}
		return NewToken(lexeme, TokenKindIdentifier)
	} else if r == '[' {
		var eof bool
		for r, eof = l.r.readRune(); !eof; r, eof = l.r.readRune() {
			if r == ']' {
				break
			}
		}
		lexeme := l.r.slice(offsetStart, l.r.getOffset())
		if eof {
			return NewToken(lexeme, TokenKindErrorUnexpectedEOF)
		}
		return NewToken(lexeme, TokenKindIdentifier)
	} else { // r == '`'
		var eof bool
		for r, eof = l.r.readRune(); !eof; r, eof = l.r.readRune() {
			if r == '`' {
				if pr, peof := l.r.peekRune(); peof || pr != '`' {
					break
				}
				l.r.readRune()
			}
		}
		lexeme := l.r.slice(offsetStart, l.r.getOffset())
		if eof {
			return NewToken(lexeme, TokenKindErrorUnexpectedEOF)
		}
		return NewToken(lexeme, TokenKindIdentifier)
	}
}

// string scans a string.
func (l *Lexer) string() *Token {
	var (
		eof bool
		r   rune
	)
	offsetStart := l.r.getOffset()
	l.r.readRune()
	for r, eof = l.r.readRune(); !eof; r, eof = l.r.readRune() {
		if r == '\'' {
			if pr, peof := l.r.peekRune(); peof || pr != '\'' {
				break
			}
			l.r.readRune()
		}
	}
	lexeme := l.r.slice(offsetStart, l.r.getOffset())
	if eof {
		return NewToken(lexeme, TokenKindErrorUnexpectedEOF)
	}
	return NewToken(lexeme, TokenKindString)
}

// BUG: number starting with '0' causes a panic.
// numeric scans a numeric literal.
func (l *Lexer) numeric() *Token {
	offsetStart := l.r.getOffset()
	rs, _ := l.r.peekNRunes(2)
	if (l.isNumeric(rs[0]) && rs[0] != '0') || (l.isNumeric(rs[0]) && rs[1] != 'x' && rs[1] != 'X') {
		if l.numericDigits() {
			return NewToken(l.r.slice(offsetStart, l.r.getOffset()), TokenKindNumeric)
		}

		r, _ := l.r.peekRune()
		if r == '.' {
			l.r.readRune()
			r, eof := l.r.peekRune()
			if eof || !l.isNumeric(r) {
				return NewToken(l.r.slice(offsetStart, l.r.getOffset()), TokenKindNumeric)
			}
			if l.numericDigits() {
				return NewToken(l.r.slice(offsetStart, l.r.getOffset()), TokenKindNumeric)
			}
		}

		l.numericExponentialPart()
		return NewToken(l.r.slice(offsetStart, l.r.getOffset()), TokenKindNumeric)
	} else if rs[0] == '.' {
		l.r.readRune()
		if l.numericDigits() {
			return NewToken(l.r.slice(offsetStart, l.r.getOffset()), TokenKindNumeric)
		}

		l.numericExponentialPart()
		return NewToken(l.r.slice(offsetStart, l.r.getOffset()), TokenKindNumeric)
	} else { // len(rs) == 2 && rs[0] == '0' && (rs[1] == 'x' || rs[1] == 'X') {
		l.r.readRune()
		l.r.readRune()
		l.numericHexDigits()
		return NewToken(l.r.slice(offsetStart, l.r.getOffset()), TokenKindNumeric)
	}
}

// numericDigits scans the part of a numeric literal where digits and underscores can apear.
func (l *Lexer) numericDigits() (eof bool) {
	var r rune
	for r, eof = l.r.readRune(); !eof; r, eof = l.r.readRune() {
		if r == '_' {
			pr, peof := l.r.peekRune()
			if peof || !l.isNumeric(pr) {
				l.r.unreadRune()
				return false
			}
		} else if !l.isNumeric(r) {
			l.r.unreadRune()
			break
		}
	}
	return
}

// numericHexDigits scans the part of a hexadecimal numeric literal where hexadecimal digits and underscores can apear.
func (l *Lexer) numericHexDigits() (eof bool) {
	var r rune
	for r, eof = l.r.readRune(); !eof; r, eof = l.r.readRune() {
		if r == '_' {
			pr, peof := l.r.peekRune()
			if peof || !l.isHexadecimal(pr) {
				l.r.unreadRune()
				return false
			}
		} else if !l.isHexadecimal(r) {
			l.r.unreadRune()
			break
		}
	}
	return
}

// numericExponentialPart scans the exponential part of a numeric literal. It doesn't expect the next runes to be of an
// exponential part of a numeric literal. If they are not then match will be false and the reader will not be advanced.
func (l *Lexer) numericExponentialPart() (match bool, eof bool) {
	if match = l.isStartOfNumericExponentialPart(); !match {
		return
	}
	l.r.readRune()
	r, _ := l.r.peekRune()
	if r == '-' || r == '+' {
		l.r.readRune()
	}
	eof = l.numericDigits()
	return
}

// isStartOfNumericExponentialPart reports if the next runes are the start of the exponential part of a numeric literal.
// It dont advances the reader.
func (l *Lexer) isStartOfNumericExponentialPart() (is bool) {
	rs, _ := l.r.peekNRunes(3)
	if len(rs) < 2 || rs[0] != 'e' && rs[0] != 'E' {
		return
	}
	if !l.isNumeric(rs[1]) && rs[1] != '-' && rs[1] != '+' {
		return
	}
	var withSign bool
	if rs[1] == '+' || rs[1] == '-' {
		withSign = true
	}
	if withSign && len(rs) < 3 {
		return
	}
	if withSign && !l.isNumeric(rs[2]) {
		return
	}
	return true
}

// sqlComment scans a SQL-style comment.
func (l *Lexer) sqlComment() *Token {
	offsetStart := l.r.getOffset()
	l.r.readRune()
	l.r.readRune()
	for r, eof := l.r.readRune(); !eof; r, eof = l.r.readRune() {
		if r == '\n' {
			l.r.unreadRune()
			break
		}
	}
	return NewToken(l.r.slice(offsetStart, l.r.getOffset()), TokenKindSQLComment)
}

// cComment scans a C-style comment.
func (l *Lexer) cComment() *Token {
	offsetStart := l.r.getOffset()
	l.r.readRune()
	l.r.readRune()
	for r, eof := l.r.readRune(); !eof; r, eof = l.r.readRune() {
		if r != '*' {
			continue
		}

		pr, peof := l.r.peekRune()
		if peof {
			break
		}
		if pr == '/' {
			l.r.readRune()
			break
		}
	}
	return NewToken(l.r.slice(offsetStart, l.r.getOffset()), TokenKindCComment)
}

// questionVariable scans a question variable.
func (l *Lexer) questionVariable() *Token {
	var r rune
	var eof bool
	offsetStart := l.r.getOffset()
	l.r.readRune()
	for r, eof = l.r.readRune(); !eof; r, eof = l.r.readRune() {
		if !l.isNumeric(r) {
			break
		}
	}
	if !eof {
		l.r.unreadRune()
	}
	return NewToken(l.r.slice(offsetStart, l.r.getOffset()), TokenKindQuestionVariable)
}

// colonVariable scans a colon variable.
func (l *Lexer) colonVariable() *Token {
	var r rune
	var eof bool
	offsetStart := l.r.getOffset()
	l.r.readRune()
	if r, eof = l.r.peekRune(); eof {
		return NewToken(l.r.slice(offsetStart, l.r.getOffset()), TokenKindErrorUnexpectedEOF)
	} else if !l.isAlphanumeric(r) && r != '$' {
		return NewToken(l.r.slice(offsetStart, l.r.getOffset()), TokenKindErrorInvalidCharacterAfter)
	}

	kind := l.parameterName(TokenKindColonVariable)

	return NewToken(l.r.slice(offsetStart, l.r.getOffset()), kind)
}

// atVariable scans an at variable.
func (l *Lexer) atVariable() *Token {
	var r rune
	var eof bool
	offsetStart := l.r.getOffset()
	l.r.readRune()
	if r, eof = l.r.peekRune(); eof {
		return NewToken(l.r.slice(offsetStart, l.r.getOffset()), TokenKindErrorUnexpectedEOF)
	} else if !l.isAlphanumeric(r) && r != '$' {
		return NewToken(l.r.slice(offsetStart, l.r.getOffset()), TokenKindErrorInvalidCharacterAfter)
	}

	kind := l.parameterName(TokenKindAtVariable)

	return NewToken(l.r.slice(offsetStart, l.r.getOffset()), kind)
}

// dollarVariable scans a dollar variable.
func (l *Lexer) dollarVariable() *Token {
	var r rune
	var eof bool
	offsetStart := l.r.getOffset()
	l.r.readRune()
	if r, eof = l.r.peekRune(); eof {
		return NewToken(l.r.slice(offsetStart, l.r.getOffset()), TokenKindErrorUnexpectedEOF)
	} else if !l.isAlphanumeric(r) && r != '$' {
		return NewToken(l.r.slice(offsetStart, l.r.getOffset()), TokenKindErrorInvalidCharacterAfter)
	}

	kind := l.parameterName(TokenKindDollarVariable)

	return NewToken(l.r.slice(offsetStart, l.r.getOffset()), kind)
}

func (l *Lexer) parameterName(k TokenKind) TokenKind {
	for r, eof := l.r.readRune(); !eof; r, eof = l.r.readRune() {
		if r == ':' {
			pr, peof := l.r.peekRune()
			if peof || pr != ':' {
				l.r.unreadRune()
				break
			}
			l.r.readRune()
		} else if r == '(' {
			var r2 rune
			var eof2 bool
			for r2, eof2 = l.r.readRune(); !eof2; r2, eof2 = l.r.readRune() {
				if r2 == ')' {
					break
				}
			}
			if eof2 {
				return TokenKindErrorUnexpectedEOF
			}
			break
		} else if !l.isAlphanumeric(r) && r != '$' {
			l.r.unreadRune()
			break
		}
	}

	return k
}

// operator scans an operator.
func (l *Lexer) operator() *Token {
	offsetStart := l.r.getOffset()
	r, _ := l.r.readRune()
	rs, _ := l.r.peekNRunes(2)
	var kind TokenKind
	switch r {
	case '-':
		if len(rs) > 0 && rs[0] == '>' {
			if len(rs) > 1 && rs[1] == '>' {
				kind = TokenKindMinusGreaterThanGreaterThan
				l.r.readRune()
				l.r.readRune()
			} else {
				kind = TokenKindMinusGreaterThan
				l.r.readRune()
			}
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
		r, eof := l.r.peekRune()
		if eof || r != '=' {
			kind = TokenKindEqual
		} else {
			kind = TokenKindEqualEqual
			l.r.readRune()
		}
	case '<':
		r, eof := l.r.peekRune()
		if eof || !strings.ContainsRune("=><", r) {
			kind = TokenKindLessThan
		} else if r == '=' {
			kind = TokenKindLessThanOrEqual
			l.r.readRune()
		} else if r == '<' {
			kind = TokenKindLessThanLessThan
			l.r.readRune()
		} else {
			kind = TokenKindLessThanGreaterThan
			l.r.readRune()
		}
	case '>':
		r, eof := l.r.peekRune()
		if eof || !strings.ContainsRune("=>", r) {
			kind = TokenKindGreaterThan
		} else if r == '=' {
			kind = TokenKindGreaterThanEqual
			l.r.readRune()
		} else {
			kind = TokenKindGreaterThanGreaterThan
			l.r.readRune()
		}
	case '!':
		r, eof := l.r.readRune()
		if eof {
			return NewToken(l.r.slice(offsetStart, l.r.getOffset()), TokenKindErrorUnexpectedEOF)
		}
		if r == '=' {
			kind = TokenKindExclamationEqual
		} else {
			l.r.unreadRune()
			return NewToken(l.r.slice(offsetStart, l.r.getOffset()), TokenKindErrorInvalidCharacterAfter)
		}
	default: // r == '|'
		r, eof := l.r.peekRune()
		if eof || r != '|' {
			kind = TokenKindPipe
		} else {
			kind = TokenKindPipePipe
			l.r.readRune()
		}
	}
	lexeme := l.r.slice(offsetStart, l.r.getOffset())
	return NewToken(lexeme, kind)
}

// whiteSpace scans white spaces.
func (l *Lexer) whiteSpace() *Token {
	var (
		eof bool
		r   rune
	)
	offsetStart := l.r.getOffset()
	for r, eof = l.r.readRune(); !eof && l.isWhiteSpace(r); r, eof = l.r.readRune() {
	}
	if !eof {
		l.r.unreadRune()
	}
	return NewToken(l.r.slice(offsetStart, l.r.getOffset()), TokenKindWhiteSpace)
}

// invalidCharacter scans an invalid character.
func (l *Lexer) invalidCharacter() *Token {
	startOffset := l.r.getOffset()
	l.r.readRune()
	return NewToken(l.r.slice(startOffset, l.r.getOffset()), TokenKindErrorInvalidCharacter)
}

// isWhiteSpace reports whether the rune is white space (with respect to the SQLite SQL dialect).
func (l *Lexer) isWhiteSpace(r rune) bool {
	return strings.ContainsRune("\t\n\x0C\x0D ", r)
}

// isAlphabetic reports whether the rune is alphabetic (with respect to the SQLite SQL dialect).
func (l *Lexer) isAlphabetic(r rune) bool {
	return r == '_' || (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || r > 0x7F
}

// isNumeric reports whether the rune is numeric (with respect to the SQLite SQL dialect).
func (l *Lexer) isNumeric(r rune) bool {
	return r >= '0' && r <= '9'
}

// isAlphanumeric reports whether the rune is alphanumeric (with respect to the SQLite SQL dialect).
func (l *Lexer) isAlphanumeric(r rune) bool {
	return l.isAlphabetic(r) || l.isNumeric(r)
}

// isHexadecimal reports whether the rune is hexadecimal (with respect to the SQLite SQL dialect).
func (l *Lexer) isHexadecimal(r rune) bool {
	return l.isNumeric(r) || (r >= 'a' && r <= 'f') || (r >= 'A' && r <= 'F')
}

// reader reads from the code.
type reader struct {
	// code is the code to be read.
	code []byte
	// offset is the current offset on code.
	offset int64
}

// newReader creates a new reader that reads from code.
func newReader(code []byte) *reader {
	return &reader{
		code: code,
	}
}

// readRune reads the next rune from the code. It panics on error.
func (r *reader) readRune() (rn rune, eof bool) {
	rn, size := utf8.DecodeRune(r.code[r.offset:])
	if rn == utf8.RuneError {
		if size == 0 {
			return 0, true
		} else {
			panic(errors.New("utf-8 encoding invalid"))
		}
	}
	r.offset += int64(size)
	return
}

// peekRune returns the next rune but dont advances the lexer, this means that if readRune is called it will return the same rune.
// Similarly for the EOF.
func (r *reader) peekRune() (rn rune, eof bool) {
	rn, size := utf8.DecodeRune(r.code[r.offset:])
	if rn == utf8.RuneError {
		if size == 0 {
			return 0, true
		} else {
			panic(errors.New("utf-8 encoding invalid"))
		}
	}
	return
}

// peekNRunes returns the next n runes but dont advances the lexer. It can returns less than n runes if EOF is found before
// n runes are read.
func (r *reader) peekNRunes(n int) (rs []rune, eof bool) {
	offset := r.getOffset()
	for range n {
		rn, size := utf8.DecodeRune(r.code[offset:])
		if rn == utf8.RuneError {
			if size == 0 {
				return rs, true
			} else {
				panic(errors.New("utf-8 encoding invalid"))
			}
		}
		rs = append(rs, rn)
		offset += int64(size)
	}

	return
}

// unreadRune seek to the start of the rune before the current offset. If the current or resulting offset is at
// the start of the code then onStart will be true.
func (r *reader) unreadRune() (onStart bool) {
	if r.offset == 0 {
		return true
	}
	for i := r.offset - 1; i >= 0; i-- {
		if utf8.RuneStart(r.code[i]) {
			r.offset = i
			return r.offset == 0
		}
	}
	panic(errors.New("utf-8 encoding invalid"))
}

// getOffset returns the current offset.
func (r *reader) getOffset() int64 {
	return r.offset
}

// slice returns r.code[offsetStart:offsetEnd].
func (r *reader) slice(offsetStart, offsetEnd int64) string {
	return string(r.code[offsetStart:offsetEnd])
}
