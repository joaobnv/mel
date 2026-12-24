// This package deals with a parse tree of the SQL.
package parsetree

import (
	"errors"
	"strconv"

	"github.com/joaobnv/mel/sqlite/v3_46_1/token"
)

// Kind is the kind of the tree.
type Kind int

const (
	KindAdd Kind = iota
	KindAddColumn
	KindAlterTable
	KindAnalyze
	KindAnd
	KindAttach
	KindBegin
	KindBetween
	KindBindParameter
	KindBitAnd
	KindBitNot
	KindBitOr
	KindCTE
	KindCase
	KindCast
	KindCheckColumnConstraint
	KindCheckTableConstraint
	KindCollate
	KindCollateColumnConstraint
	KindCollationName
	KindCollationTableOrIndexName
	KindColumnAlias
	KindColumnConstraint
	KindColumnDefinition
	KindColumnName
	KindColumnReference
	KindCommaList
	KindCommit
	KindCompoundOperator
	KindCompoundSelect
	KindConcatenate
	KindConflictClause
	KindConstraintName
	KindCreateIndex
	KindCreateTable
	KindCreateTrigger
	KindCreateView
	KindCreateVirtualTable
	KindDefaultColumnConstraint
	KindDelete
	KindDetach
	KindDivide
	KindDropColumn
	KindDropIndex
	KindDropTable
	KindDropTrigger
	KindDropView
	KindElse
	KindEqual
	KindErrorMessage
	KindErrorUnexpectedEOF
	KindExists
	KindExplain
	KindExplainQueryPlan
	KindExpression
	KindExtract1
	KindExtract2
	KindFileName
	KindFilterClause
	KindForeignKeyClause
	KindForeignKeyColumnConstraint
	KindForeignKeyTableConstraint
	KindFrameSpec
	KindFrameSpecBetween
	KindFromClause
	KindFunctionArguments
	KindFunctionCall
	KindFunctionName
	KindGeneratedColumnConstraint
	KindGlob
	KindGreaterThan
	KindGreaterThanOrEqual
	KindGroupByClause
	KindHavingClause
	KindIn
	KindIndexName
	KindIndexedColumn
	KindInsert
	KindInsertValuesItem
	KindInsertValuesList
	KindIs
	KindIsDistinctFrom
	KindIsNot
	KindIsNotDistinctFrom
	KindIsnull
	KindJoinClause
	KindJoinConstraint
	KindJoinOperator
	KindLeftShift
	KindLessThan
	KindLessThanOrEqual
	KindLike
	KindLimitClause
	KindMatch
	KindMod
	KindModuleArgument
	KindModuleName
	KindMultiply
	KindNegate
	KindNot
	KindNotBetween
	KindNotEqual
	KindNotGlob
	KindNotIn
	KindNotLike
	KindNotMatch
	KindNotNull
	KindNotNullColumnConstraint
	KindNotRegexp
	KindNotnull
	KindOr
	KindOrderByClause
	KindOrderingTerm
	KindOverClause
	KindParenExpression
	KindParenSelect
	KindPartitionBy
	KindPragma
	KindPragmaName
	KindPragmaValue
	KindPrefixPlus
	KindPrimaryKeyColumnConstraint
	KindPrimaryKeyTableConstraint
	KindQualifiedTableName
	KindRaise
	KindRegexp
	KindReindex
	KindRelease
	KindRenameColumn
	KindRenameTo
	KindResultColumn
	KindReturningClause
	KindReturningItem
	KindRightShift
	KindRollback
	KindSQLStatement
	KindSavepoint
	KindSavepointName
	KindSchemaIndexOrTableName
	KindSchemaName
	KindSelectCore
	KindSimpleSelect
	KindSkipped
	KindSubtract
	KindTableAlias
	KindTableConstraint
	KindTableFunctionName
	KindTableName
	KindTableOption
	KindTableOrIndexName
	KindTableOrSubquery
	KindToken
	KindTriggerBody
	KindTriggerName
	KindTypeName
	KindUniqueColumnConstraint
	KindUniqueTableConstraint
	KindUpdate
	KindUpdateSetItem
	KindUpsertClause
	KindUpsertClauseItem
	KindVacuum
	KindValuesClause
	KindValuesItem
	KindViewName
	KindWhen
	KindWhereClause
	KindWindowClause
	KindWindowClauseItem
	KindWindowDefinition
	KindWindowName
	KindWithClause
)

// String returns a string representation of k.
func (k Kind) String() string {
	if k < 0 || int(k) >= len(kindStrings) {
		return strconv.Itoa(int(k))
	}
	return kindStrings[k]
}

// kindStrings contains the string representation of the kinds. Note that the value of a kind is the index of your string
// representation.
var kindStrings = []string{
	"Add", "AddColumn", "AlterTable", "Analyze", "And", "Attach", "Begin", "Between", "BindParameter", "BitAnd", "BitNot", "BitOr", "CTE", "Case", "Cast",
	"CheckColumnConstraint", "CheckTableConstraint", "Collate", "CollateColumnConstraint", "CollationName", "CollationTableOrIndexName", "ColumnAlias",
	"ColumnConstraint", "ColumnDefinition", "ColumnName", "ColumnReference", "CommaList", "Commit", "CompoundOperator", "CompoundSelect", "Concatenate",
	"ConflictClause", "ConstraintName", "CreateIndex", "CreateTable", "CreateTrigger", "CreateView", "CreateVirtualTable", "DefaultColumnConstraint",
	"Delete", "Detach", "Divide", "DropColumn", "DropIndex", "DropTable", "DropTrigger", "DropView", "Else", "Equal", "ErrorMessage", "ErrorUnexpectedEOF",
	"Exists", "Explain", "ExplainQueryPlan", "Expression", "Extract1", "Extract2", "FileName", "FilterClause", "ForeignKeyClause", "ForeignKeyColumnConstraint",
	"ForeignKeyTableConstraint", "FrameSpec", "FrameSpecBetween", "FromClause", "FunctionArguments", "FunctionCall", "FunctionName", "GeneratedColumnConstraint",
	"Glob", "GreaterThan", "GreaterThanOrEqual", "GroupByClause", "HavingClause", "In", "IndexName", "IndexedColumn", "Insert", "InsertValuesItem",
	"InsertValuesList", "Is", "IsDistinctFrom", "IsNot", "IsNotDistinctFrom", "Isnull", "JoinClause", "JoinConstraint", "JoinOperator", "LeftShift", "LessThan",
	"LessThanOrEqual", "Like", "LimitClause", "Match", "Mod", "ModuleArgument", "ModuleName", "Multiply", "Negate", "Not", "NotBetween", "NotEqual", "NotGlob",
	"NotIn", "NotLike", "NotMatch", "NotNull", "NotNullColumnConstraint", "NotRegexp", "Notnull", "Or", "OrderByClause", "OrderingTerm", "OverClause",
	"ParenExpression", "ParenSelect", "PartitionBy", "Pragma", "PragmaName", "PragmaValue", "PrefixPlus", "PrimaryKeyColumnConstraint", "PrimaryKeyTableConstraint",
	"QualifiedTableName", "Raise", "Regexp", "Reindex", "Release", "RenameColumn", "RenameTo", "ResultColumn", "ReturningClause", "ReturningItem", "RightShift",
	"Rollback", "SQLStatement", "Savepoint", "SavepointName", "SchemaIndexOrTableName", "SchemaName", "SelectCore", "SimpleSelect", "Skipped", "Subtract",
	"TableAlias", "TableConstraint", "TableFunctionName", "TableName", "TableOption", "TableOrIndexName", "TableOrSubquery", "Token", "TriggerBody", "TriggerName",
	"TypeName", "UniqueColumnConstraint", "UniqueTableConstraint", "Update", "UpdateSetItem", "UpsertClause", "UpsertClauseItem", "Vacuum", "ValuesClause",
	"ValuesItem", "ViewName", "When", "WhereClause", "WindowClause", "WindowClauseItem", "WindowDefinition", "WindowName", "WithClause",
}

// Tree is a parse tree
type Tree struct {
	kind     Kind
	children []*Tree
	tok      *token.Token
}

func NewNonTerminal(kind Kind) *Tree {
	return &Tree{kind: kind}
}

func NewTerminal(kind Kind, tok *token.Token) *Tree {
	return &Tree{kind: kind, tok: tok}
}

func (t *Tree) Kind() Kind {
	return t.kind
}

func (t *Tree) SetKind(k Kind) {
	t.kind = k
}

func (t *Tree) AddChild(c *Tree) {
	if t.tok != nil {
		panic(errors.New("a terminal cannot have children"))
	}
	t.children = append(t.children, c)
}

func (t *Tree) NumberOfChildren() int {
	return len(t.children)
}

// Children is a iterator for the children of t.
func (t *Tree) Children(yield func(*Tree) bool) {
	for i := range t.children {
		if !yield(t.children[i]) {
			return
		}
	}
}

func (t *Tree) Token() *token.Token {
	return t.tok
}
