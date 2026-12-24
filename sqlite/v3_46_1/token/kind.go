package token

import (
	"strconv"
)

// Kind is the type of a token.
type Kind int

const (
	// key words
	KindAbort Kind = iota
	KindAction
	KindAdd
	KindAfter
	KindAll
	KindAlter
	KindAlways
	KindAnalyze
	KindAnd
	KindAs
	KindAsc
	KindAttach
	KindAutoincrement
	KindBefore
	KindBegin
	KindBetween
	KindBy
	KindCascade
	KindCase
	KindCast
	KindCheck
	KindCollate
	KindColumn
	KindCommit
	KindConflict
	KindConstraint
	KindCreate
	KindCross
	KindCurrent
	KindCurrentDate
	KindCurrentTime
	KindCurrentTimestamp
	KindDatabase
	KindDefault
	KindDeferrable
	KindDeferred
	KindDelete
	KindDesc
	KindDetach
	KindDistinct
	KindDo
	KindDrop
	KindEach
	KindElse
	KindEnd
	KindEscape
	KindExcept
	KindExclude
	KindExclusive
	KindExists
	KindExplain
	KindFail
	KindFilter
	KindFirst
	KindFollowing
	KindFor
	KindForeign
	KindFrom
	KindFull
	KindGenerated
	KindGlob
	KindGroup
	KindGroups
	KindHaving
	KindIf
	KindIgnore
	KindImmediate
	KindIn
	KindIndex
	KindIndexed
	KindInitially
	KindInner
	KindInsert
	KindInstead
	KindIntersect
	KindInto
	KindIs
	KindIsnull
	KindJoin
	KindKey
	KindLast
	KindLeft
	KindLike
	KindLimit
	KindMatch
	KindMaterialized
	KindNatural
	KindNo
	KindNot
	KindNothing
	KindNotnull
	KindNull
	KindNulls
	KindOf
	KindOffset
	KindOn
	KindOr
	KindOrder
	KindOthers
	KindOuter
	KindOver
	KindPartition
	KindPlan
	KindPragma
	KindPreceding
	KindPrimary
	KindQuery
	KindRaise
	KindRange
	KindRecursive
	KindReferences
	KindRegexp
	KindReindex
	KindRelease
	KindRename
	KindReplace
	KindRestrict
	KindReturning
	KindRight
	KindRollback
	KindRow
	KindRowId
	KindRows
	KindSavepoint
	KindSelect
	KindSet
	KindStored
	KindStrict
	KindTable
	KindTemp
	KindTemporary
	KindThen
	KindTies
	KindTo
	KindTransaction
	KindTrigger
	KindUnbounded
	KindUnion
	KindUnique
	KindUpdate
	KindUsing
	KindVacuum
	KindValues
	KindView
	KindVirtual
	KindWhen
	KindWhere
	KindWindow
	KindWith
	KindWithout
	// end of keywords
	KindIdentifier
	KindString
	KindBlob
	KindNumeric
	KindSQLComment
	KindCComment
	KindQuestionVariable
	KindColonVariable
	KindAtVariable
	KindDollarVariable
	KindMinus
	KindMinusGreaterThan
	KindMinusGreaterThanGreaterThan
	KindLeftParen
	KindRightParen
	KindSemicolon
	KindPlus
	KindAsterisk
	KindSlash
	KindPercent
	KindEqual
	KindEqualEqual
	KindLessThanOrEqual
	KindLessThanGreaterThan
	KindLessThanLessThan
	KindLessThan
	KindGreaterThanEqual
	KindGreaterThanGreaterThan
	KindGreaterThan
	KindExclamationEqual
	KindComma
	KindAmpersand
	KindTilde
	KindPipe
	KindPipePipe
	KindDot
	KindWhiteSpace
	KindErrorUnexpectedEOF
	KindErrorBlobNotHexadecimal
	KindErrorInvalidCharacter
	KindErrorInvalidCharacterAfter
	KindEOF
)

// String returns a string representation of k.
func (k Kind) String() string {
	if k < 0 || int(k) >= len(kindStrings) {
		return strconv.Itoa(int(k))
	}
	return kindStrings[k]
}

// IsKeyword reports whether this kind is of a keyword.
func (k Kind) IsKeyword() bool {
	return k >= KindAbort && k <= KindWithout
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
