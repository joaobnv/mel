package lexer

import (
	"strconv"
)

// TokenKind is the type of a token.
type TokenKind int

const (
	// key words
	TokenKindAbort TokenKind = iota
	TokenKindAction
	TokenKindAdd
	TokenKindAfter
	TokenKindAll
	TokenKindAlter
	TokenKindAlways
	TokenKindAnalyze
	TokenKindAnd
	TokenKindAs
	TokenKindAsc
	TokenKindAttach
	TokenKindAutoincrement
	TokenKindBefore
	TokenKindBegin
	TokenKindBetween
	TokenKindBy
	TokenKindCascade
	TokenKindCase
	TokenKindCast
	TokenKindCheck
	TokenKindCollate
	TokenKindColumn
	TokenKindCommit
	TokenKindConflict
	TokenKindConstraint
	TokenKindCreate
	TokenKindCross
	TokenKindCurrent
	TokenKindCurrentDate
	TokenKindCurrentTime
	TokenKindCurrentTimestamp
	TokenKindDatabase
	TokenKindDefault
	TokenKindDeferrable
	TokenKindDeferred
	TokenKindDelete
	TokenKindDesc
	TokenKindDetach
	TokenKindDistinct
	TokenKindDo
	TokenKindDrop
	TokenKindEach
	TokenKindElse
	TokenKindEnd
	TokenKindEscape
	TokenKindExcept
	TokenKindExclude
	TokenKindExclusive
	TokenKindExists
	TokenKindExplain
	TokenKindFail
	TokenKindFilter
	TokenKindFirst
	TokenKindFollowing
	TokenKindFor
	TokenKindForeign
	TokenKindFrom
	TokenKindFull
	TokenKindGenerated
	TokenKindGlob
	TokenKindGroup
	TokenKindGroups
	TokenKindHaving
	TokenKindIf
	TokenKindIgnore
	TokenKindImmediate
	TokenKindIn
	TokenKindIndex
	TokenKindIndexed
	TokenKindInitially
	TokenKindInner
	TokenKindInsert
	TokenKindInstead
	TokenKindIntersect
	TokenKindInto
	TokenKindIs
	TokenKindIsnull
	TokenKindJoin
	TokenKindKey
	TokenKindLast
	TokenKindLeft
	TokenKindLike
	TokenKindLimit
	TokenKindMatch
	TokenKindMaterialized
	TokenKindNatural
	TokenKindNo
	TokenKindNot
	TokenKindNothing
	TokenKindNotnull
	TokenKindNull
	TokenKindNulls
	TokenKindOf
	TokenKindOffset
	TokenKindOn
	TokenKindOr
	TokenKindOrder
	TokenKindOthers
	TokenKindOuter
	TokenKindOver
	TokenKindPartition
	TokenKindPlan
	TokenKindPragma
	TokenKindPreceding
	TokenKindPrimary
	TokenKindQuery
	TokenKindRaise
	TokenKindRange
	TokenKindRecursive
	TokenKindReferences
	TokenKindRegexp
	TokenKindReindex
	TokenKindRelease
	TokenKindRename
	TokenKindReplace
	TokenKindRestrict
	TokenKindReturning
	TokenKindRight
	TokenKindRollback
	TokenKindRow
	TokenKindRowId
	TokenKindRows
	TokenKindSavepoint
	TokenKindSelect
	TokenKindSet
	TokenKindStored
	TokenKindStrict
	TokenKindTable
	TokenKindTemp
	TokenKindTemporary
	TokenKindThen
	TokenKindTies
	TokenKindTo
	TokenKindTransaction
	TokenKindTrigger
	TokenKindUnbounded
	TokenKindUnion
	TokenKindUnique
	TokenKindUpdate
	TokenKindUsing
	TokenKindVacuum
	TokenKindValues
	TokenKindView
	TokenKindVirtual
	TokenKindWhen
	TokenKindWhere
	TokenKindWindow
	TokenKindWith
	TokenKindWithout
	// end of keywords
	TokenKindIdentifier
	TokenKindString
	TokenKindBlob
	TokenKindNumeric
	TokenKindSQLComment
	TokenKindCComment
	TokenKindQuestionVariable
	TokenKindColonVariable
	TokenKindAtVariable
	TokenKindDollarVariable
	TokenKindMinus
	TokenKindMinusGreaterThan
	TokenKindMinusGreaterThanGreaterThan
	TokenKindLeftParen
	TokenKindRightParen
	TokenKindSemicolon
	TokenKindPlus
	TokenKindAsterisk
	TokenKindSlash
	TokenKindPercent
	TokenKindEqual
	TokenKindEqualEqual
	TokenKindLessThanOrEqual
	TokenKindLessThanGreaterThan
	TokenKindLessThanLessThan
	TokenKindLessThan
	TokenKindGreaterThanEqual
	TokenKindGreaterThanGreaterThan
	TokenKindGreaterThan
	TokenKindExclamationEqual
	TokenKindComma
	TokenKindAmpersand
	TokenKindTilde
	TokenKindPipe
	TokenKindPipePipe
	TokenKindDot
	TokenKindWhiteSpace
	TokenKindErrorUnexpectedEOF
	TokenKindErrorBlobNotHexadecimal
	TokenKindErrorInvalidCharacter
	TokenKindErrorInvalidCharacterAfter
	TokenKindEOF
)

// String returns a string representation of k.
func (k TokenKind) String() string {
	if k < 0 || int(k) >= len(kindStrings) {
		return strconv.Itoa(int(k))
	}
	return kindStrings[k]
}

// IsKeyword reports whether this kind is of a keyword.
func (k TokenKind) IsKeyword() bool {
	return k >= TokenKindAbort && k <= TokenKindWithout
}

// kindStrings contains the string representation of the kinds. Note that the value of a kind is the index of your string
// representation.
var kindStrings = []string{
	"Abort", "Action", "Add", "After", "All", "Alter", "Always", "Analyze", "And", "As", "Asc", "Attach", "Autoincrement", "Before", "Begin",
	"Between", "By", "Cascade", "Case", "Cast", "Check", "Collate", "Column", "Commit", "Conflict", "Constraint", "Create", "Cross", "Current",
	"CurrentDate", "CurrentTime", "CurrentTimestamp", "Database", "Default", "Deferrable", "Deferred", "Delete", "Desc", "Detach",
	"Distinct", "Do", "Drop", "Each", "Else", "End", "Escape", "Except", "Exclude", "Exclusive", "Exists", "Explain", "Fail", "Filter",
	"First", "Following", "For", "Foreign", "From", "Full", "Generated", "Glob", "Group", "Groups", "Having", "If", "Ignore", "Immediate",
	"In", "Index", "Indexed", "Initially", "Inner", "Insert", "Instead", "Intersect", "Into", "Is", "Isnull", "Join", "Key", "Last", "Left",
	"Like", "Limit", "Match", "Materialized", "Natural", "No", "Not", "Nothing", "Notnull", "Null", "Nulls", "Of", "Offset", "On", "Or", "Order",
	"Others", "Outer", "Over", "Partition", "Plan", "Pragma", "Preceding", "Primary", "Query", "Raise", "Range", "Recursive", "References", "Regexp",
	"Reindex", "Release", "Rename", "Replace", "Restrict", "Returning", "Right", "Rollback", "Row", "RowId", "Rows", "Savepoint", "Select", "Set",
	"Stored", "Strict", "Table", "Temp", "Temporary", "Then", "Ties", "To", "Transaction", "Trigger", "Unbounded", "Union", "Unique", "Update", "Using",
	"Vacuum", "Values", "View", "Virtual", "When", "Where", "Window", "With", "Without", "Identifier", "String", "Blob", "Numeric", "SQLComment",
	"CComment", "QuestionVariable", "ColonVariable", "AtVariable", "DollarVariable", "Minus", "MinusGreaterThan", "MinusGreaterThanGreaterThan",
	"LeftParen", "RightParen", "Semicolon", "Plus", "Asterisk", "Slash", "Percent", "Equal", "EqualEqual", "LessThanOrEqual", "LessThanGreaterThan",
	"LessThanLessThan", "LessThan", "GreaterThanEqual", "GreaterThanGreaterThan", "GreaterThan", "ExclamationEqual", "Comma", "Ampersand", "Tilde",
	"Pipe", "PipePipe", "Dot", "WhiteSpace", "ErrorUnexpectedEOF", "ErrorBlobNotHexadecimal", "ErrorInvalidCharacter", "ErrorInvalidCharacterAfter", "EOF",
}
