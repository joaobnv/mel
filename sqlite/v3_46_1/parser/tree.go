package parser

import (
	"errors"
	"strconv"

	"github.com/joaobnv/mel/sqlite/v3_46_1/lexer"
)

// treeKind is the kind of the tree.
type treeKind int

const (
	treeKindAdd treeKind = iota
	treeKindAddColumn
	treeKindAlterTable
	treeKindAnalyze
	treeKindAnd
	treeKindAttach
	treeKindBegin
	treeKindBetween
	treeKindBindParameter
	treeKindBitAnd
	treeKindBitNot
	treeKindBitOr
	treeKindCTE
	treeKindCase
	treeKindCast
	treeKindCheckColumnConstraint
	treeKindCheckTableConstraint
	treeKindCollate
	treeKindCollateColumnConstraint
	treeKindCollationName
	treeKindCollationTableOrIndexName
	treeKindColumnAlias
	treeKindColumnConstraint
	treeKindColumnDefinition
	treeKindColumnName
	treeKindColumnReference
	treeKindCommaList
	treeKindCommit
	treeKindCompoundOperator
	treeKindCompoundSelect
	treeKindConcatenate
	treeKindConflictClause
	treeKindConstraintName
	treeKindCreateIndex
	treeKindCreateTable
	treeKindCreateTrigger
	treeKindCreateView
	treeKindCreateVirtualTable
	treeKindDefaultColumnConstraint
	treeKindDelete
	treeKindDetach
	treeKindDivide
	treeKindDropColumn
	treeKindDropIndex
	treeKindDropTable
	treeKindDropTrigger
	treeKindDropView
	treeKindElse
	treeKindEqual
	treeKindErrorMessage
	treeKindErrorUnexpectedEOF
	treeKindExists
	treeKindExplain
	treeKindExplainQueryPlan
	treeKindExpression
	treeKindExtract1
	treeKindExtract2
	treeKindFileName
	treeKindFilterClause
	treeKindForeignKeyClause
	treeKindForeignKeyColumnConstraint
	treeKindForeignKeyTableConstraint
	treeKindFrameSpec
	treeKindFrameSpecBetween
	treeKindFromClause
	treeKindFunctionArguments
	treeKindFunctionCall
	treeKindFunctionName
	treeKindGeneratedColumnConstraint
	treeKindGlob
	treeKindGreaterThan
	treeKindGreaterThanOrEqual
	treeKindGroupByClause
	treeKindHavingClause
	treeKindIn
	treeKindIndexName
	treeKindIndexedColumn
	treeKindInsert
	treeKindInsertValuesItem
	treeKindInsertValuesList
	treeKindIs
	treeKindIsDistinctFrom
	treeKindIsNot
	treeKindIsNotDistinctFrom
	treeKindIsnull
	treeKindJoinClause
	treeKindJoinConstraint
	treeKindJoinOperator
	treeKindLeftShift
	treeKindLessThan
	treeKindLessThanOrEqual
	treeKindLike
	treeKindLimitClause
	treeKindMatch
	treeKindMod
	treeKindModuleArgument
	treeKindModuleName
	treeKindMultiply
	treeKindNegate
	treeKindNot
	treeKindNotBetween
	treeKindNotEqual
	treeKindNotGlob
	treeKindNotIn
	treeKindNotLike
	treeKindNotMatch
	treeKindNotNull
	treeKindNotNullColumnConstraint
	treeKindNotRegexp
	treeKindNotnull
	treeKindOr
	treeKindOrderByClause
	treeKindOrderingTerm
	treeKindOverClause
	treeKindParenExpression
	treeKindParenSelect
	treeKindPartitionBy
	treeKindPragma
	treeKindPragmaName
	treeKindPragmaValue
	treeKindPrefixPlus
	treeKindPrimaryKeyColumnConstraint
	treeKindPrimaryKeyTableConstraint
	treeKindQualifiedTableName
	treeKindRaise
	treeKindRegexp
	treeKindReindex
	treeKindRelease
	treeKindRenameColumn
	treeKindRenameTo
	treeKindResultColumn
	treeKindReturningClause
	treeKindReturningItem
	treeKindRightShift
	treeKindRollback
	treeKindSQLStatement
	treeKindSavepoint
	treeKindSavepointName
	treeKindSchemaIndexOrTableName
	treeKindSchemaName
	treeKindSelectCore
	treeKindSimpleSelect
	treeKindSkipped
	treeKindSubtract
	treeKindTableAlias
	treeKindTableConstraint
	treeKindTableFunctionName
	treeKindTableName
	treeKindTableOption
	treeKindTableOrIndexName
	treeKindTableOrSubquery
	treeKindToken
	treeKindTriggerBody
	treeKindTriggerName
	treeKindTypeName
	treeKindUniqueColumnConstraint
	treeKindUniqueTableConstraint
	treeKindUpdate
	treeKindUpdateSetItem
	treeKindUpsertClause
	treeKindUpsertClauseItem
	treeKindVacuum
	treeKindValuesClause
	treeKindValuesItem
	treeKindViewName
	treeKindWhen
	treeKindWhereClause
	treeKindWindowClause
	treeKindWindowClauseItem
	treeKindWindowDefinition
	treeKindWindowName
	treeKindWithClause
)

// String returns a string representation of k.
func (k treeKind) String() string {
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

// tree is a parse tree
type tree struct {
	kind     treeKind
	children []*tree
	tok      *lexer.Token
}

func newNonTerminal(kind treeKind) *tree {
	return &tree{kind: kind}
}

func newTerminal(kind treeKind, tok *lexer.Token) *tree {
	return &tree{kind: kind, tok: tok}
}

func (t *tree) addChild(c *tree) {
	if t.isTerminal() {
		panic(errors.New("a terminal cannot have children"))
	}
	t.children = append(t.children, c)
}

func (t *tree) isTerminal() bool {
	return t.tok != nil
}
