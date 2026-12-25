// This package deals with the parsing of the SQL.
package parser

// TODO: implement the quote rule exceptions: lang_keywords.html.
// TODO: handle tables named TEMP, and also columns named TEMP.
// TODO: create a method tableRef
// TODO: create the methods ifNotExists and ifExists

import (
	"fmt"
	"slices"
	"strings"

	"github.com/joaobnv/mel/sqlite/v3_46_1/lexer"
)

type syntaxError struct {
	msg      string
	expected []lexer.TokenKind
	got      *lexer.Token
}

func (se *syntaxError) Error() string {
	if se.msg != "" {
		return se.msg
	}
	if len(se.expected) == 1 {
		return fmt.Sprintf("expecting %s, got %s", se.expected[0], se.got.Kind)
	}
	return fmt.Sprintf("expecting %s, got %s", se.expected, se.got.Kind)
}

// Parser is a parser for the SQL.
type Parser struct {
	// comments contains the comments for the current SQLStatement being parsed.
	comments map[*lexer.Token][]*lexer.Token
	// tok contains the current look ahead tokens.
	tok [4]*lexer.Token
	// l is the lexer.
	l         *lexer.Lexer
	treeStack []*tree
}

// New creates a parser.
func New(l *lexer.Lexer) *Parser {
	return &Parser{
		l: l,
	}
}

// SQLStatement parses a SQLStatement and returns your parse tree and a map containing the comments found.
func (p *Parser) SQLStatement() (c *tree, comments map[*lexer.Token][]*lexer.Token) {
	comments = make(map[*lexer.Token][]*lexer.Token)
	p.comments = comments

	if p.tok[0] == nil {
		p.advance()
		p.advance()
		p.advance()
		p.advance()
	}

	p.pushKind(treeKindSQLStatement)

	var explain bool
	if p.isSeq(lexer.TokenKindExplain, lexer.TokenKindQuery) {
		p.pushKind(treeKindExplainQueryPlan)
		p.termReq(lexer.TokenKindExplain)
		p.termReq(lexer.TokenKindQuery)
		p.termReq(lexer.TokenKindPlan)
		explain = true
	} else if p.is(lexer.TokenKindExplain) {
		p.pushKind(treeKindExplain)
		p.termReq(lexer.TokenKindExplain)
		explain = true
	}

	switch p.tok[0].Kind {
	case lexer.TokenKindAlter:
		p.alterTable()
	case lexer.TokenKindAnalyze:
		p.analyze()
	case lexer.TokenKindAttach:
		p.attach()
	case lexer.TokenKindBegin:
		p.begin()
	case lexer.TokenKindCommit, lexer.TokenKindEnd:
		p.commit()
	case lexer.TokenKindRollback:
		p.rollback()
	case lexer.TokenKindCreate:
		p.create()
	case lexer.TokenKindDelete:
		p.delete(nil)
	case lexer.TokenKindDetach:
		p.detach()
	case lexer.TokenKindDrop:
		p.drop()
	case lexer.TokenKindInsert, lexer.TokenKindReplace:
		p.insert(nil)
	case lexer.TokenKindWith:
		p.with()
	case lexer.TokenKindPragma:
		p.pragma()
	case lexer.TokenKindReindex:
		p.reindex()
	case lexer.TokenKindRelease:
		p.release()
	case lexer.TokenKindSavepoint:
		p.savepoint()
	case lexer.TokenKindSelect, lexer.TokenKindValues:
		p.selectStatement(nil)
	case lexer.TokenKindUpdate:
		p.update(nil)
	case lexer.TokenKindVacuum:
		p.vacuum()
	default:
		p.errorUnexpected()
	}

	if explain {
		p.addChild(p.pop())
	}

	p.term(lexer.TokenKindSemicolon, lexer.TokenKindEOF)

	p.comments = nil
	return p.pop(), comments
}

// alterTable parses a alter table statement.
func (p *Parser) alterTable() {
	p.pushChild(treeKindAlterTable)
	defer p.pop()

	p.termReq(lexer.TokenKindAlter)
	p.termReq(lexer.TokenKindTable)

	if p.isSeq(lexer.TokenKindIdentifier, lexer.TokenKindDot) {
		p.termKind(treeKindSchemaName, lexer.TokenKindIdentifier)
		p.termReq(lexer.TokenKindDot)
	}

	p.termKindReq(treeKindTableName, lexer.TokenKindIdentifier)

	switch p.token(lexer.TokenKindRename, lexer.TokenKindAdd, lexer.TokenKindDrop) {
	case lexer.TokenKindRename:
		switch p.tokenPos(1, lexer.TokenKindTo, lexer.TokenKindColumn, lexer.TokenKindIdentifier) {
		case lexer.TokenKindTo:
			p.alterTableRenameTo()
		default:
			p.alterTableRenameColumn()
		}
	case lexer.TokenKindAdd:
		p.alterTableAddColumn()
	case lexer.TokenKindDrop:
		p.alterTableDropColumn()
	}
}

func (p *Parser) alterTableRenameTo() {
	p.pushChild(treeKindRenameTo)
	defer p.pop()

	p.termReq(lexer.TokenKindRename)
	p.termReq(lexer.TokenKindTo)
	p.termKindReq(treeKindTableName, lexer.TokenKindIdentifier)
}

func (p *Parser) alterTableRenameColumn() {
	p.pushChild(treeKindRenameColumn)
	defer p.pop()

	p.termReq(lexer.TokenKindRename)
	p.term(lexer.TokenKindColumn)
	p.termKindReq(treeKindColumnName, lexer.TokenKindIdentifier)
	p.termReq(lexer.TokenKindTo)
	p.termKindReq(treeKindColumnName, lexer.TokenKindIdentifier)
}

func (p *Parser) alterTableAddColumn() {
	p.pushChild(treeKindAddColumn)
	defer p.pop()

	p.termReq(lexer.TokenKindAdd)
	p.term(lexer.TokenKindColumn)
	p.token(lexer.TokenKindIdentifier)
	p.columnDefinition()
}

func (p *Parser) alterTableDropColumn() {
	p.pushChild(treeKindDropColumn)
	defer p.pop()

	p.termReq(lexer.TokenKindDrop)
	p.term(lexer.TokenKindColumn)
	p.termKindReq(treeKindColumnName, lexer.TokenKindIdentifier)
}

func (p *Parser) columnDefinitionList() {
	p.pushChild(treeKindCommaList)
	defer p.pop()

	p.columnDefinition()
	for p.isSeq(lexer.TokenKindComma, lexer.TokenKindIdentifier) {
		p.term(lexer.TokenKindComma)
		p.columnDefinition()
	}
}

// columnDefinition parses a column definition.
func (p *Parser) columnDefinition() {
	p.pushChild(treeKindColumnDefinition)
	defer p.pop()

	p.termKindReq(treeKindColumnName, lexer.TokenKindIdentifier)

	if p.is(lexer.TokenKindIdentifier) {
		p.typeName()
	}

	for p.isAnyOf(lexer.TokenKindConstraint, lexer.TokenKindPrimary, lexer.TokenKindNot, lexer.TokenKindUnique, lexer.TokenKindCheck,
		lexer.TokenKindDefault, lexer.TokenKindCollate, lexer.TokenKindReferences, lexer.TokenKindGenerated, lexer.TokenKindAs) {
		p.columnConstraint()
	}
}

// typeName parses a type name.
func (p *Parser) typeName() {
	p.pushChild(treeKindTypeName)
	defer p.pop()

	p.termReq(lexer.TokenKindIdentifier)
	p.term(lexer.TokenKindIdentifier)

	if !p.term(lexer.TokenKindLeftParen) {
		return
	}

	p.signedNumber()

	if p.term(lexer.TokenKindRightParen) {
		return
	}

	p.termReq(lexer.TokenKindComma)
	p.signedNumber()
	p.termReq(lexer.TokenKindRightParen)
}

func (p *Parser) signedNumber() {
	p.term(lexer.TokenKindMinus, lexer.TokenKindPlus)
	p.termReq(lexer.TokenKindNumeric)
}

// columnConstraint parses a column constraint.
func (p *Parser) columnConstraint() {
	p.pushChild(treeKindColumnConstraint)
	defer p.pop()

	if p.term(lexer.TokenKindConstraint) {
		p.termKindReq(treeKindConstraintName, lexer.TokenKindIdentifier)
	}

	switch p.token(lexer.TokenKindPrimary, lexer.TokenKindNot, lexer.TokenKindUnique, lexer.TokenKindCheck, lexer.TokenKindDefault,
		lexer.TokenKindCollate, lexer.TokenKindReferences, lexer.TokenKindGenerated, lexer.TokenKindAs) {
	case lexer.TokenKindPrimary:
		p.primaryKeyColumnConstraint()
	case lexer.TokenKindNot:
		p.notNullColumnConstraint()
	case lexer.TokenKindUnique:
		p.uniqueColumnConstraint()
	case lexer.TokenKindCheck:
		p.checkColumnConstraint()
	case lexer.TokenKindDefault:
		p.defaultColumnConstraint()
	case lexer.TokenKindCollate:
		p.collateColumnConstraint()
	case lexer.TokenKindReferences:
		p.foreignKeyColumnConstraint()
	case lexer.TokenKindGenerated, lexer.TokenKindAs:
		p.generatedColumnConstraint()
	}
}

// primaryKeyColumnConstraint parses a primary key column constraint clause.
func (p *Parser) primaryKeyColumnConstraint() {
	p.pushChild(treeKindPrimaryKeyColumnConstraint)
	defer p.pop()

	p.termReq(lexer.TokenKindPrimary)
	p.termReq(lexer.TokenKindKey)
	p.term(lexer.TokenKindAsc, lexer.TokenKindDesc)
	p.conflictClause()
	p.term(lexer.TokenKindAutoincrement)
}

// notNullColumnConstraint parses a not null column constraint clause.
func (p *Parser) notNullColumnConstraint() {
	p.pushChild(treeKindNotNullColumnConstraint)
	defer p.pop()

	p.termReq(lexer.TokenKindNot)
	p.termReq(lexer.TokenKindNull)
	p.conflictClause()
}

// uniqueColumnConstraint parses a unique column constraint clause.
func (p *Parser) uniqueColumnConstraint() {
	p.pushChild(treeKindUniqueColumnConstraint)
	defer p.pop()

	p.termReq(lexer.TokenKindUnique)
	p.conflictClause()
}

// checkColumnConstraint parses a check column constraint clause.
func (p *Parser) checkColumnConstraint() {
	p.pushChild(treeKindCheckColumnConstraint)
	defer p.pop()

	p.termReq(lexer.TokenKindCheck)
	p.termReq(lexer.TokenKindLeftParen)
	p.expression()
	p.termReq(lexer.TokenKindRightParen)
}

// defaultColumnConstraint parses a default column constraint clause.
func (p *Parser) defaultColumnConstraint() {
	p.pushChild(treeKindDefaultColumnConstraint)
	defer p.pop()

	p.termReq(lexer.TokenKindDefault)

	if p.term(lexer.TokenKindLeftParen) {
		p.expression()
		p.termReq(lexer.TokenKindRightParen)
	} else if p.isLiteralValue() {
		p.termReq()
	} else { // note that a numeric token is a literal value
		p.token(lexer.TokenKindPlus, lexer.TokenKindMinus)
		p.signedNumber()
	}
}

// collateColumnConstraint parses a collate column constraint clause.
func (p *Parser) collateColumnConstraint() {
	p.pushChild(treeKindCollateColumnConstraint)
	defer p.pop()

	p.termReq(lexer.TokenKindCollate)
	p.termKindReq(treeKindCollationName, lexer.TokenKindIdentifier)
}

// generatedColumnConstraint parses a generated column constraint clause.
func (p *Parser) generatedColumnConstraint() {
	p.pushChild(treeKindGeneratedColumnConstraint)
	defer p.pop()

	if p.term(lexer.TokenKindGenerated) {
		p.termReq(lexer.TokenKindAlways)
	}

	p.termReq(lexer.TokenKindAs)
	p.termReq(lexer.TokenKindLeftParen)
	p.expression()
	p.termReq(lexer.TokenKindRightParen)
	p.term(lexer.TokenKindStored, lexer.TokenKindVirtual)
}

// foreignKeyColumnConstraint parses a foreignKey column constraint clause.
func (p *Parser) foreignKeyColumnConstraint() {
	p.pushChild(treeKindForeignKeyColumnConstraint)
	defer p.pop()

	p.foreignKeyClause()
}

// foreignKeyClause parses a foreign key clause.
func (p *Parser) foreignKeyClause() {
	p.pushChild(treeKindForeignKeyClause)
	defer p.pop()

	p.termReq(lexer.TokenKindReferences)
	p.termKindReq(treeKindTableName, lexer.TokenKindIdentifier)

	if p.term(lexer.TokenKindLeftParen) {
		p.columnNameList()
		p.termReq(lexer.TokenKindRightParen)
	}

	if !p.isAnyOf(lexer.TokenKindOn, lexer.TokenKindMatch, lexer.TokenKindDeferrable, lexer.TokenKindNot) {
		return
	}
	for p.isAnyOf(lexer.TokenKindOn, lexer.TokenKindMatch) {
		switch p.token(lexer.TokenKindOn, lexer.TokenKindMatch) {
		case lexer.TokenKindOn:
			p.foreignKeyOn()
		case lexer.TokenKindMatch:
			p.foreignKeyMatch()
		}
	}

	if !p.isAnyOf(lexer.TokenKindDeferrable, lexer.TokenKindNot) {
		return
	}

	p.term(lexer.TokenKindNot)
	p.termReq(lexer.TokenKindDeferrable)

	if p.term(lexer.TokenKindInitially) {
		p.termReq(lexer.TokenKindDeferred, lexer.TokenKindImmediate)
	}
}

func (p *Parser) foreignKeyOn() {
	p.termReq(lexer.TokenKindOn)
	p.termReq(lexer.TokenKindDelete, lexer.TokenKindUpdate)

	switch p.token(lexer.TokenKindSet, lexer.TokenKindCascade, lexer.TokenKindRestrict, lexer.TokenKindNo) {
	case lexer.TokenKindSet:
		p.termReq(lexer.TokenKindSet)
		p.termReq(lexer.TokenKindNull, lexer.TokenKindDefault)
	case lexer.TokenKindCascade:
		p.termReq(lexer.TokenKindCascade)
	case lexer.TokenKindRestrict:
		p.termReq(lexer.TokenKindRestrict)
	case lexer.TokenKindNo:
		p.termReq(lexer.TokenKindNo)
		p.termReq(lexer.TokenKindAction)
	}
}

func (p *Parser) foreignKeyMatch() {
	p.termReq(lexer.TokenKindMatch)
	p.termReq(lexer.TokenKindIdentifier)
}

// conflictClause parses a conflict clause.
func (p *Parser) conflictClause() {
	if !p.is(lexer.TokenKindOn) {
		return
	}

	p.pushChild(treeKindConflictClause)
	defer p.pop()

	p.termReq(lexer.TokenKindOn)
	p.termReq(lexer.TokenKindConflict)
	p.termReq(lexer.TokenKindRollback, lexer.TokenKindAbort, lexer.TokenKindFail, lexer.TokenKindIgnore, lexer.TokenKindReplace)
}

// analyze parses a analyze statement.
func (p *Parser) analyze() {
	p.pushChild(treeKindAnalyze)
	defer p.pop()

	p.termReq(lexer.TokenKindAnalyze)

	if p.isSeq(lexer.TokenKindIdentifier, lexer.TokenKindDot) {
		p.termKindReq(treeKindSchemaName, lexer.TokenKindIdentifier)
		p.termReq(lexer.TokenKindDot)
		p.termKindReq(treeKindTableOrIndexName, lexer.TokenKindIdentifier)
	} else {
		p.termKindReq(treeKindSchemaIndexOrTableName, lexer.TokenKindIdentifier)
	}
}

// attach parses a attach statement.
func (p *Parser) attach() {
	p.pushChild(treeKindAttach)
	defer p.pop()

	p.termReq(lexer.TokenKindAttach)
	p.term(lexer.TokenKindDatabase)
	p.expression()
	p.termReq(lexer.TokenKindAs)
	p.termKindReq(treeKindSchemaName, lexer.TokenKindIdentifier)
}

// begin parses a begin statement.
func (p *Parser) begin() {
	p.pushChild(treeKindBegin)
	defer p.pop()

	p.termReq(lexer.TokenKindBegin)
	p.term(lexer.TokenKindDeferred, lexer.TokenKindImmediate, lexer.TokenKindExclusive)
	p.term(lexer.TokenKindTransaction)
}

// commit parses a commit statement.
func (p *Parser) commit() {
	p.pushChild(treeKindCommit)
	defer p.pop()

	p.termReq(lexer.TokenKindCommit, lexer.TokenKindEnd)
	p.term(lexer.TokenKindTransaction)
}

// rollback parses a rollback statement.
func (p *Parser) rollback() {
	p.pushChild(treeKindRollback)
	defer p.pop()

	p.termReq(lexer.TokenKindRollback)
	p.term(lexer.TokenKindTransaction)

	if p.term(lexer.TokenKindTo) {
		p.term(lexer.TokenKindSavepoint)
		p.termKindReq(treeKindSavepointName, lexer.TokenKindIdentifier)
	}
}

func (p *Parser) create() {
	if p.isSeq(lexer.TokenKindCreate, lexer.TokenKindIndex) || p.isSeq(lexer.TokenKindCreate, lexer.TokenKindUnique) {
		p.createIndex()
	} else if p.isSeq(lexer.TokenKindCreate, lexer.TokenKindTable) {
		p.createTable()
	} else if p.isSeq(lexer.TokenKindCreate, lexer.TokenKindTrigger) {
		p.createTrigger()
	} else if p.isSeq(lexer.TokenKindCreate, lexer.TokenKindView) {
		p.createView()
	} else if p.isSeq(lexer.TokenKindCreate, lexer.TokenKindTemp) || p.isSeq(lexer.TokenKindCreate, lexer.TokenKindTemporary) {
		if p.isPos(2, lexer.TokenKindTable) {
			p.createTable()
		} else if p.isPos(2, lexer.TokenKindTrigger) {
			p.createTrigger()
		} else if p.isPos(2, lexer.TokenKindView) {
			p.createView()
		}
	} else { // if p.isSeq(lexer.TokenKindCreate, lexer.TokenKindVirtual)
		p.createVirtualTable()
	}
}

// createIndex parses a create index statement.
func (p *Parser) createIndex() {
	p.pushChild(treeKindCreateIndex)
	defer p.pop()

	p.termReq(lexer.TokenKindCreate)
	p.term(lexer.TokenKindUnique)
	p.termReq(lexer.TokenKindIndex)

	if p.term(lexer.TokenKindIf) {
		p.termReq(lexer.TokenKindNot)
		p.termReq(lexer.TokenKindExists)
	}

	if p.isSeq(lexer.TokenKindIdentifier, lexer.TokenKindDot) {
		p.termKind(treeKindSchemaName, lexer.TokenKindIdentifier)
		p.termReq(lexer.TokenKindDot)
	}
	p.termKindReq(treeKindIndexName, lexer.TokenKindIdentifier)

	p.termReq(lexer.TokenKindOn)
	p.termKindReq(treeKindTableName, lexer.TokenKindIdentifier)

	p.termReq(lexer.TokenKindLeftParen)
	p.indexedColumnExprList()
	p.termReq(lexer.TokenKindRightParen)

	if p.term(lexer.TokenKindWhere) {
		p.expression()
	}
}

func (p *Parser) indexedColumnList() {
	p.list(p.indexedColumn)
}

// indexedColumn parses a indexed column.
func (p *Parser) indexedColumn() {
	p.pushChild(treeKindIndexedColumn)
	defer p.pop()

	p.termKindReq(treeKindColumnName, lexer.TokenKindIdentifier)

	if p.term(lexer.TokenKindCollate) {
		p.termKind(treeKindCollationName, lexer.TokenKindIdentifier)
	}

	p.term(lexer.TokenKindAsc, lexer.TokenKindDesc)
}

func (p *Parser) indexedColumnExprList() {
	p.list(p.indexedColumnExpr)
}

func (p *Parser) indexedColumnExpr() {
	p.pushChild(treeKindIndexedColumn)
	defer p.pop()

	// the collate part is handled by the expression parser
	p.expression()
	p.term(lexer.TokenKindAsc, lexer.TokenKindDesc)
}

// createTable parses a create table statement.
func (p *Parser) createTable() {
	p.pushChild(treeKindCreateTable)
	defer p.pop()

	p.termReq(lexer.TokenKindCreate)
	p.term(lexer.TokenKindTemp, lexer.TokenKindTemporary)
	p.termReq(lexer.TokenKindTable)

	if p.term(lexer.TokenKindIf) {
		p.termReq(lexer.TokenKindNot)
		p.termReq(lexer.TokenKindExists)
	}

	if p.isSeq(lexer.TokenKindIdentifier, lexer.TokenKindDot) {
		p.termKind(treeKindSchemaName, lexer.TokenKindIdentifier)
		p.termReq(lexer.TokenKindDot)
	} else if p.isSeq(lexer.TokenKindTemp, lexer.TokenKindDot) {
		p.termKind(treeKindSchemaName, lexer.TokenKindTemp)
		p.termReq(lexer.TokenKindDot)
	}

	p.termKindReq(treeKindTableName, lexer.TokenKindIdentifier)

	switch p.token(lexer.TokenKindLeftParen, lexer.TokenKindAs) {
	case lexer.TokenKindLeftParen:
		p.createTableColumns()
	case lexer.TokenKindAs:
		p.createTableSelect()
	}
}

func (p *Parser) createTableColumns() {
	p.termReq(lexer.TokenKindLeftParen)
	p.columnDefinitionList()

	if p.term(lexer.TokenKindComma) {
		p.tableConstraintList()
	}

	p.termReq(lexer.TokenKindRightParen)
	p.tableOptions()
}

func (p *Parser) createTableSelect() {
	p.termReq(lexer.TokenKindAs)
	p.selectStatement(p.withClause())
}

// tableConstraintList parses a list of tale constraints in a create table.
func (p *Parser) tableConstraintList() {
	p.list(p.tableConstraint)
}

// tableConstraint parses a table constraint clause.
func (p *Parser) tableConstraint() {
	p.pushChild(treeKindTableConstraint)
	defer p.pop()

	if p.term(lexer.TokenKindConstraint) {
		p.termKindReq(treeKindConstraintName, lexer.TokenKindIdentifier)
	}

	switch p.token(lexer.TokenKindPrimary, lexer.TokenKindUnique, lexer.TokenKindCheck, lexer.TokenKindForeign) {
	case lexer.TokenKindPrimary:
		p.primaryKeyTableConstraint()
	case lexer.TokenKindUnique:
		p.uniqueTableConstraint()
	case lexer.TokenKindCheck:
		p.checkTableConstraint()
	case lexer.TokenKindForeign:
		p.foreignKeyTableConstraint()
	}
}

// primaryKeyTableConstraint parses a primary key table constraint clause.
func (p *Parser) primaryKeyTableConstraint() {
	p.pushChild(treeKindPrimaryKeyTableConstraint)
	defer p.pop()

	p.termReq(lexer.TokenKindPrimary)
	p.termReq(lexer.TokenKindKey)
	p.termReq(lexer.TokenKindLeftParen)
	p.indexedColumnList()
	p.termReq(lexer.TokenKindRightParen)
	p.conflictClause()
}

// uniqueTableConstraint parses a unique table constraint clause.
func (p *Parser) uniqueTableConstraint() {
	p.pushChild(treeKindUniqueTableConstraint)
	defer p.pop()

	p.termReq(lexer.TokenKindUnique)
	p.termReq(lexer.TokenKindLeftParen)
	p.indexedColumnList()
	p.termReq(lexer.TokenKindRightParen)
	p.conflictClause()
}

// checkTableConstraint parses a check table constraint clause.
func (p *Parser) checkTableConstraint() {
	p.pushChild(treeKindCheckTableConstraint)
	defer p.pop()

	p.termReq(lexer.TokenKindCheck)
	p.termReq(lexer.TokenKindLeftParen)
	p.expression()
	p.termReq(lexer.TokenKindRightParen)
}

// foreignKeyTableConstraint parses a foreign key table constraint clause.
func (p *Parser) foreignKeyTableConstraint() {
	p.pushChild(treeKindForeignKeyTableConstraint)
	defer p.pop()

	p.termReq(lexer.TokenKindForeign)
	p.termReq(lexer.TokenKindKey)
	p.termReq(lexer.TokenKindLeftParen)
	p.columnNameList()
	p.termReq(lexer.TokenKindRightParen)
	p.foreignKeyClause()
}

// tableOptions parses a table options clause.
func (p *Parser) tableOptions() {
	if !p.isAnyOf(lexer.TokenKindWithout, lexer.TokenKindStrict) {
		return
	}

	p.list(p.tableOption)
}

// tableOption parses a table option.
func (p *Parser) tableOption() {
	p.pushChild(treeKindTableOption)
	defer p.pop()

	switch p.token(lexer.TokenKindWithout, lexer.TokenKindStrict) {
	case lexer.TokenKindWithout:
		p.term()
		p.termReq(lexer.TokenKindRowId)
	case lexer.TokenKindStrict:
		p.term()
	}
}

// columnNameList parses a list of column names.
func (p *Parser) columnNameList() {
	p.list(func() { p.termKindReq(treeKindColumnName, lexer.TokenKindIdentifier) })
}

// createTrigger parses a create trigger statement.
func (p *Parser) createTrigger() {
	p.pushChild(treeKindCreateTrigger)
	defer p.pop()

	p.termReq(lexer.TokenKindCreate)
	p.term(lexer.TokenKindTemp, lexer.TokenKindTemporary)
	p.termReq(lexer.TokenKindTrigger)

	if p.term(lexer.TokenKindIf) {
		p.termReq(lexer.TokenKindNot)
		p.termReq(lexer.TokenKindExists)
	}

	if p.isAnyOf(lexer.TokenKindIdentifier, lexer.TokenKindTemp) && p.isPos(1, lexer.TokenKindDot) {
		p.termKind(treeKindSchemaName)
		p.termReq(lexer.TokenKindDot)
	}
	p.termKindReq(treeKindTriggerName, lexer.TokenKindIdentifier)

	if p.isAnyOf(lexer.TokenKindBefore, lexer.TokenKindAfter) {
		p.term()
	} else if p.is(lexer.TokenKindInstead) {
		p.term()
		p.termReq(lexer.TokenKindOf)
	}

	switch p.token(lexer.TokenKindDelete, lexer.TokenKindInsert, lexer.TokenKindUpdate) {
	case lexer.TokenKindDelete, lexer.TokenKindInsert:
		p.term()
	case lexer.TokenKindUpdate:
		p.term()
		if p.term(lexer.TokenKindOf) {
			p.columnNameList()
		}
	}

	p.termReq(lexer.TokenKindOn)
	p.termKindReq(treeKindTableName, lexer.TokenKindIdentifier)

	if p.term(lexer.TokenKindFor) {
		p.termReq(lexer.TokenKindEach)
		p.termReq(lexer.TokenKindRow)
	}

	if p.term(lexer.TokenKindWhen) {
		p.expression()
	}

	p.triggerBody()
}

// triggerBody parses the body of a create trigger statement.
func (p *Parser) triggerBody() {
	p.pushChild(treeKindTriggerBody)
	defer p.pop()

	p.termReq(lexer.TokenKindBegin)

	for {
		withClause := p.withClause()
		switch p.token(lexer.TokenKindDelete, lexer.TokenKindInsert, lexer.TokenKindSelect, lexer.TokenKindUpdate) {
		case lexer.TokenKindDelete:
			p.delete(withClause)
		case lexer.TokenKindInsert:
			p.insert(withClause)
		case lexer.TokenKindSelect:
			p.selectStatement(withClause)
		case lexer.TokenKindUpdate:
			p.update(withClause)
		}

		p.termReq(lexer.TokenKindSemicolon)

		if p.is(lexer.TokenKindEnd) {
			break
		}
	}

	p.termReq(lexer.TokenKindEnd)
}

// createView parses a create view statement.
func (p *Parser) createView() {
	p.pushChild(treeKindCreateView)
	defer p.pop()

	p.termReq(lexer.TokenKindCreate)
	p.term(lexer.TokenKindTemp, lexer.TokenKindTemporary)
	p.termReq(lexer.TokenKindView)

	if p.term(lexer.TokenKindIf) {
		p.termReq(lexer.TokenKindNot)
		p.termReq(lexer.TokenKindExists)
	}

	if p.isAnyOf(lexer.TokenKindIdentifier, lexer.TokenKindTemp) && p.isPos(1, lexer.TokenKindDot) {
		p.termKind(treeKindSchemaName)
		p.termReq(lexer.TokenKindDot)
	}
	p.termKindReq(treeKindViewName, lexer.TokenKindIdentifier)

	if p.term(lexer.TokenKindLeftParen) {
		p.columnNameList()
		p.termReq(lexer.TokenKindRightParen)
	}

	p.termReq(lexer.TokenKindAs)
	p.selectStatement(p.withClause())
}

// createVirtualTable parses a create virtual table statement.
func (p *Parser) createVirtualTable() {
	p.pushChild(treeKindCreateVirtualTable)
	defer p.pop()

	p.termReq(lexer.TokenKindCreate)
	p.termReq(lexer.TokenKindVirtual)
	p.termReq(lexer.TokenKindTable)

	if p.term(lexer.TokenKindIf) {
		p.termReq(lexer.TokenKindNot)
		p.termReq(lexer.TokenKindExists)
	}

	if p.isAnyOf(lexer.TokenKindIdentifier, lexer.TokenKindTemp) && p.isPos(1, lexer.TokenKindDot) {
		p.termKind(treeKindSchemaName)
		p.termReq(lexer.TokenKindDot)
	}
	p.termKindReq(treeKindTableName, lexer.TokenKindIdentifier)

	p.termReq(lexer.TokenKindUsing)
	p.termKindReq(treeKindModuleName, lexer.TokenKindIdentifier)

	if p.term(lexer.TokenKindLeftParen) {
		p.moduleArgumentList()
		p.termReq(lexer.TokenKindRightParen)
	}
}

// moduleArgumentList parses a list of module arguments separated by comma.
func (p *Parser) moduleArgumentList() {
	p.list(p.moduleArgument)
}

// moduleArgument parses a module argument in a create virtual table statement.
func (p *Parser) moduleArgument() {
	p.pushChild(treeKindModuleArgument)
	defer p.pop()

	var found bool
	for {
		if p.term(lexer.TokenKindLeftParen) {
			found = true
			p.moduleArgumentInner()
			p.termReq(lexer.TokenKindRightParen)
		} else if p.isAnyOf(lexer.TokenKindComma, lexer.TokenKindRightParen) {
			if found {
				break
			} else {
				p.errorUnexpected()
			}
		} else if p.is(lexer.TokenKindEOF) {
			p.errorUnexpected()
		} else {
			found = true
			p.termReq()
		}
	}
}

// moduleArgumentInner parses a part of a module argument. The part is delimited by parenthesis.
func (p *Parser) moduleArgumentInner() {
	for {
		if p.term(lexer.TokenKindLeftParen) {
			p.moduleArgumentInner()
			p.termReq(lexer.TokenKindRightParen)
		} else if p.is(lexer.TokenKindRightParen) {
			break
		} else if p.is(lexer.TokenKindEOF) {
			p.errorUnexpected()
		} else {
			p.term()
		}
	}
}

func (p *Parser) errorUnexpected() {
	panic(&syntaxError{msg: fmt.Sprintf("unexpected %s", p.tok[0].Kind)})
}

// delete parses a delete statement.
func (p *Parser) delete(withClause *tree) {
	p.pushChild(treeKindDelete)
	defer p.pop()

	if withClause != nil {
		p.addChild(withClause)
	}

	p.termReq(lexer.TokenKindDelete)
	p.termReq(lexer.TokenKindFrom)
	p.qualifiedTableName()
	p.whereClause()
	p.returningClause()
	p.orderByClause()
	p.limitClause()
}

// withClause parses a with clause.
func (p *Parser) withClause() *tree {
	if !p.is(lexer.TokenKindWith) {
		return nil
	}

	p.pushKind(treeKindWithClause)

	p.termReq(lexer.TokenKindWith)
	p.term(lexer.TokenKindRecursive)
	p.cteList()

	return p.pop()
}

// cteList parses a list of CTEs in a with clause.
func (p *Parser) cteList() {
	p.list(p.cte)
}

// cte parses a common table expression.
func (p *Parser) cte() {
	p.pushChild(treeKindCTE)
	defer p.pop()

	p.termKindReq(treeKindTableName, lexer.TokenKindIdentifier)

	if p.term(lexer.TokenKindLeftParen) {
		p.columnNameList()
		p.termReq(lexer.TokenKindRightParen)
	}

	p.termReq(lexer.TokenKindAs)
	if p.term(lexer.TokenKindNot) {
		p.termReq(lexer.TokenKindMaterialized)
	} else {
		p.term(lexer.TokenKindMaterialized)
	}

	p.termReq(lexer.TokenKindLeftParen)
	p.selectStatement(p.withClause())
	p.termReq(lexer.TokenKindRightParen)
}

// qualifiedTableName parses a qualified table name.
func (p *Parser) qualifiedTableName() {
	p.pushChild(treeKindQualifiedTableName)
	defer p.pop()

	if p.isAnyOf(lexer.TokenKindIdentifier, lexer.TokenKindTemp) && p.isPos(1, lexer.TokenKindDot) {
		p.termKind(treeKindSchemaName)
		p.termReq(lexer.TokenKindDot)
	}
	p.termKindReq(treeKindTableName, lexer.TokenKindIdentifier)

	if p.term(lexer.TokenKindAs) {
		p.termKindReq(treeKindTableAlias, lexer.TokenKindIdentifier)
	}

	if p.term(lexer.TokenKindIndexed) {
		p.termReq(lexer.TokenKindBy)
		p.termKindReq(treeKindIndexName, lexer.TokenKindIdentifier)
	} else if p.term(lexer.TokenKindNot) {
		p.termReq(lexer.TokenKindIndexed)
	}
}

// returningClause parses a returning clause.
func (p *Parser) returningClause() {
	if !p.is(lexer.TokenKindReturning) {
		return
	}

	p.pushChild(treeKindReturningClause)
	defer p.pop()

	p.termReq(lexer.TokenKindReturning)
	p.returningItemList()
}

// returningItemList parses a list of itens in a returning clause.
func (p *Parser) returningItemList() {
	p.list(p.returningItem)
}

// returningItem parses a item in a returning clause.
func (p *Parser) returningItem() {
	p.pushChild(treeKindReturningItem)
	defer p.pop()

	if p.isStartOfExpression() {
		p.expression()
		if p.term(lexer.TokenKindAs) {
			p.termKindReq(treeKindColumnAlias, lexer.TokenKindIdentifier)
		} else {
			p.termKind(treeKindColumnAlias, lexer.TokenKindIdentifier)
		}
	} else if p.is(lexer.TokenKindAsterisk) {
		p.term()
	} else {
		p.errorUnexpected()
	}
}

// whereClause parses a where clause.
func (p *Parser) whereClause() {
	if !p.is(lexer.TokenKindWhere) {
		return
	}

	p.pushChild(treeKindWhereClause)
	defer p.pop()

	p.termReq(lexer.TokenKindWhere)
	p.expression()
}

// detach parses a detach statement.
func (p *Parser) detach() {
	p.pushChild(treeKindDetach)
	defer p.pop()

	p.termReq(lexer.TokenKindDetach)
	p.term(lexer.TokenKindDatabase)
	p.termKindReq(treeKindSchemaName, lexer.TokenKindIdentifier, lexer.TokenKindTemp)
}

func (p *Parser) drop() {
	switch p.tokenPos(1, lexer.TokenKindIndex, lexer.TokenKindTable, lexer.TokenKindTrigger, lexer.TokenKindView) {
	case lexer.TokenKindIndex:
		p.dropIndex()
	case lexer.TokenKindTable:
		p.dropTable()
	case lexer.TokenKindTrigger:
		p.dropTrigger()
	default: // lexer.TokenKindView
		p.dropView()
	}
}

// dropIndex parses a drop index statement.
func (p *Parser) dropIndex() {
	p.pushChild(treeKindDropIndex)
	defer p.pop()

	p.termReq(lexer.TokenKindDrop)
	p.termReq(lexer.TokenKindIndex)

	if p.term(lexer.TokenKindIf) {
		p.termReq(lexer.TokenKindExists)
	}

	if p.isAnyOf(lexer.TokenKindIdentifier, lexer.TokenKindTemp) && p.isPos(1, lexer.TokenKindDot) {
		p.termKind(treeKindSchemaName)
		p.termReq(lexer.TokenKindDot)
	}
	p.termKindReq(treeKindIndexName, lexer.TokenKindIdentifier)
}

// dropTable parses a drop table statement.
func (p *Parser) dropTable() {
	p.pushChild(treeKindDropTable)
	defer p.pop()

	p.termReq(lexer.TokenKindDrop)
	p.termReq(lexer.TokenKindTable)

	if p.term(lexer.TokenKindIf) {
		p.termReq(lexer.TokenKindExists)
	}

	if p.isAnyOf(lexer.TokenKindIdentifier, lexer.TokenKindTemp) && p.isPos(1, lexer.TokenKindDot) {
		p.termKind(treeKindSchemaName)
		p.termReq(lexer.TokenKindDot)
	}
	p.termKindReq(treeKindTableName, lexer.TokenKindIdentifier)
}

// dropTrigger parses a drop trigger statement.
func (p *Parser) dropTrigger() {
	p.pushChild(treeKindDropTrigger)
	defer p.pop()

	p.termReq(lexer.TokenKindDrop)
	p.termReq(lexer.TokenKindTrigger)

	if p.term(lexer.TokenKindIf) {
		p.termReq(lexer.TokenKindExists)
	}

	if p.isAnyOf(lexer.TokenKindIdentifier, lexer.TokenKindTemp) && p.isPos(1, lexer.TokenKindDot) {
		p.termKind(treeKindSchemaName)
		p.termReq(lexer.TokenKindDot)
	}
	p.termKindReq(treeKindTriggerName, lexer.TokenKindIdentifier)
}

// dropView parses a drop view statement.
func (p *Parser) dropView() {
	p.pushChild(treeKindDropView)
	defer p.pop()

	p.termReq(lexer.TokenKindDrop)
	p.termReq(lexer.TokenKindView)

	if p.term(lexer.TokenKindIf) {
		p.termReq(lexer.TokenKindExists)
	}

	if p.isAnyOf(lexer.TokenKindIdentifier, lexer.TokenKindTemp) && p.isPos(1, lexer.TokenKindDot) {
		p.termKind(treeKindSchemaName)
		p.termReq(lexer.TokenKindDot)
	}
	p.termKindReq(treeKindViewName, lexer.TokenKindIdentifier)
}

func (p *Parser) expressionList() {
	p.list(p.expression)
}

// expression parses a expression.
func (p *Parser) expression() {
	if !p.isStartOfExpression() {
		p.errorUnexpected()
	}

	p.pushChild(treeKindExpression)
	defer p.pop()

	p.addChild(p.expression1())
}

// expression1 parses a expression with precedence at least 1 (1 is the lowest precedence).
func (p *Parser) expression1() *tree {
	p.push(p.expression2())

	for p.is(lexer.TokenKindOr) {
		exp := p.pop()
		p.pushKind(treeKindOr)
		p.addChild(exp)

		p.termReq(lexer.TokenKindOr)

		p.addChild(p.expression2())
	}

	return p.pop()
}

// expression2 parses a expression with precedence at least 2.
func (p *Parser) expression2() *tree {
	p.push(p.expression3())

	for p.is(lexer.TokenKindAnd) {
		exp := p.pop()
		p.pushKind(treeKindAnd)
		p.addChild(exp)

		p.termReq(lexer.TokenKindAnd)

		p.addChild(p.expression3())
	}

	return p.pop()
}

// expression3 parses a expression with precedence at least 3.
func (p *Parser) expression3() *tree {
	if p.is(lexer.TokenKindNot) && !p.isPos(1, lexer.TokenKindExists) {
		return p.expression3WithNot()
	}

	return p.expression4()
}

func (p *Parser) isStartOfExpression3WithNot() bool {
	return p.is(lexer.TokenKindNot) && !p.isPos(1, lexer.TokenKindExists)
}

func (p *Parser) expression3WithNot() *tree {
	p.pushKind(treeKindNot)
	p.termReq(lexer.TokenKindNot)
	p.addChild(p.expression3())
	return p.pop()
}

func (p *Parser) expression4List() *tree {
	p.pushKind(treeKindCommaList)

	p.addChild(p.expression4())
	for p.term(lexer.TokenKindComma) {
		p.addChild(p.expression4())
	}

	return p.pop()
}

// expression4 parses a expression with precedence at least 4.
func (p *Parser) expression4() *tree {
	p.push(p.expression5())

	for {
		if p.isAnyOf(lexer.TokenKindEqual, lexer.TokenKindEqualEqual) {
			p.equal()
		} else if p.isAnyOf(lexer.TokenKindLessThanGreaterThan, lexer.TokenKindExclamationEqual) {
			p.notEqual()
		} else if p.is(lexer.TokenKindIs) {
			p.parseIsExpressions()
		} else if p.is(lexer.TokenKindBetween) {
			p.between()
		} else if p.is(lexer.TokenKindIn) {
			p.in()
		} else if p.is(lexer.TokenKindGlob) {
			p.glob()
		} else if p.is(lexer.TokenKindRegexp) {
			p.regexp()
		} else if p.is(lexer.TokenKindMatch) {
			p.match()
		} else if p.is(lexer.TokenKindLike) {
			p.like()
		} else if p.is(lexer.TokenKindIsnull) {
			p.parseIsnull()
		} else if p.is(lexer.TokenKindNotnull) {
			p.notnull()
		} else if p.is(lexer.TokenKindNot) {
			p.expression4Not()
		} else {
			break
		}
	}

	return p.pop()
}

func (p *Parser) expression4Not() {
	if p.isPos(1, lexer.TokenKindBetween) {
		p.notBetween()
	} else if p.isPos(1, lexer.TokenKindIn) {
		p.notIn()
	} else if p.isPos(1, lexer.TokenKindGlob) {
		p.notGlob()
	} else if p.isPos(1, lexer.TokenKindRegexp) {
		p.notRegexp()
	} else if p.isPos(1, lexer.TokenKindMatch) {
		p.notMatch()
	} else if p.isPos(1, lexer.TokenKindLike) {
		p.notLike()
	} else if p.isPos(1, lexer.TokenKindNull) {
		p.notNull()
	}
}

func (p *Parser) equal() {
	t := p.pop()
	p.pushKind(treeKindEqual)
	p.addChild(t)
	p.termReq(lexer.TokenKindEqual, lexer.TokenKindEqualEqual)

	if p.isStartOfExpression3WithNot() {
		p.addChild(p.expression3WithNot())
	} else {
		p.addChild(p.expression5())
	}
}

func (p *Parser) notEqual() {
	t := p.pop()
	p.pushKind(treeKindNotEqual)
	p.addChild(t)
	p.termReq(lexer.TokenKindLessThanGreaterThan, lexer.TokenKindExclamationEqual)

	if p.isStartOfExpression3WithNot() {
		p.addChild(p.expression3WithNot())
	} else {
		p.addChild(p.expression5())
	}
}

// parseIsExpressions parses a is, is not, is distinct, and is not distinct expression.
func (p *Parser) parseIsExpressions() {
	if p.isSeq(lexer.TokenKindIs, lexer.TokenKindNot, lexer.TokenKindDistinct) {
		p.parseIsNotDistinct()
	} else if p.isSeq(lexer.TokenKindIs, lexer.TokenKindNot) {
		p.parseIsNot()
	} else if p.isSeq(lexer.TokenKindIs, lexer.TokenKindDistinct) {
		p.parseIsDistinct()
	} else {
		p.parseIs()
	}
}

func (p *Parser) parseIsNot() {
	t := p.pop()
	p.pushKind(treeKindIsNot)
	p.addChild(t)

	p.termReq(lexer.TokenKindIs)
	p.termReq(lexer.TokenKindNot)

	if p.isStartOfExpression3WithNot() {
		p.addChild(p.expression3WithNot())
	} else {
		p.addChild(p.expression5())
	}
}

func (p *Parser) parseIsNotDistinct() {
	t := p.pop()
	p.pushKind(treeKindIsNotDistinctFrom)
	p.addChild(t)

	p.termReq(lexer.TokenKindIs)
	p.termReq(lexer.TokenKindNot)
	p.termReq(lexer.TokenKindDistinct)
	p.termReq(lexer.TokenKindFrom)

	if p.isStartOfExpression3WithNot() {
		p.addChild(p.expression3WithNot())
	} else {
		p.addChild(p.expression5())
	}
}

func (p *Parser) parseIsDistinct() {
	t := p.pop()
	p.pushKind(treeKindIsDistinctFrom)
	p.addChild(t)

	p.termReq(lexer.TokenKindIs)
	p.termReq(lexer.TokenKindDistinct)
	p.termReq(lexer.TokenKindFrom)

	if p.isStartOfExpression3WithNot() {
		p.addChild(p.expression3WithNot())
	} else {
		p.addChild(p.expression5())
	}
}

func (p *Parser) parseIs() {
	t := p.pop()
	p.pushKind(treeKindIs)
	p.addChild(t)

	p.termReq(lexer.TokenKindIs)
	p.addChild(p.expression5())
}

// between parses a between expression.
func (p *Parser) between() {
	t := p.pop()
	p.pushKind(treeKindBetween)
	p.addChild(t)

	p.addBetween()
}

func (p *Parser) addBetween() {
	p.termReq(lexer.TokenKindBetween)
	p.addChild(p.expression3())
	p.termReq(lexer.TokenKindAnd)
	p.addChild(p.expression3())
}

// notBetween parses a not between expression.
func (p *Parser) notBetween() {
	t := p.pop()
	p.pushKind(treeKindNotBetween)
	p.addChild(t)

	p.termReq(lexer.TokenKindNot)
	p.addBetween()
}

// in parses a in expression.
func (p *Parser) in() {
	t := p.pop()
	p.pushKind(treeKindIn)
	p.addChild(t)

	p.addIn()
}

func (p *Parser) addIn() {
	p.term(lexer.TokenKindIn)

	if p.term(lexer.TokenKindLeftParen) {
		if p.isAnyOf(lexer.TokenKindWith, lexer.TokenKindSelect) {
			p.selectStatement(p.withClause())
		} else if p.isStartOfExpression() {
			p.expressionList()
		}

		p.termReq(lexer.TokenKindRightParen)
		return
	}

	if p.isAnyOf(lexer.TokenKindIdentifier, lexer.TokenKindTemp) && p.isPos(1, lexer.TokenKindDot) {
		p.termKind(treeKindSchemaName)
		p.termReq(lexer.TokenKindDot)
	}

	if p.isSeq(lexer.TokenKindIdentifier, lexer.TokenKindLeftParen) {
		p.termKind(treeKindTableFunctionName, lexer.TokenKindIdentifier)
		p.termReq(lexer.TokenKindLeftParen)
		if p.isStartOfExpressionAtLeast4() {
			p.addChild(p.expression4List())
		}
		p.termReq(lexer.TokenKindRightParen)
	} else {
		p.termKindReq(treeKindTableName, lexer.TokenKindIdentifier)
	}
}

// notIn parses a not in expression.
func (p *Parser) notIn() {
	t := p.pop()
	p.pushKind(treeKindNotIn)
	p.addChild(t)

	p.termReq(lexer.TokenKindNot)
	p.addIn()
}

func (p *Parser) glob() {
	t := p.pop()
	p.pushKind(treeKindGlob)
	p.addChild(t)

	p.termReq(lexer.TokenKindGlob)

	if p.isStartOfExpression3WithNot() {
		p.addChild(p.expression3WithNot())
	} else {
		p.addChild(p.expression5())
	}
}

func (p *Parser) notGlob() {
	t := p.pop()
	p.pushKind(treeKindNotGlob)
	p.addChild(t)

	p.termReq(lexer.TokenKindNot)
	p.termReq(lexer.TokenKindGlob)

	if p.isStartOfExpression3WithNot() {
		p.addChild(p.expression3WithNot())
	} else {
		p.addChild(p.expression5())
	}
}

func (p *Parser) regexp() {
	t := p.pop()
	p.pushKind(treeKindRegexp)
	p.addChild(t)

	p.termReq(lexer.TokenKindRegexp)

	if p.isStartOfExpression3WithNot() {
		p.addChild(p.expression3WithNot())
	} else {
		p.addChild(p.expression5())
	}
}

func (p *Parser) notRegexp() {
	t := p.pop()
	p.pushKind(treeKindNotRegexp)
	p.addChild(t)

	p.termReq(lexer.TokenKindNot)
	p.termReq(lexer.TokenKindRegexp)

	if p.isStartOfExpression3WithNot() {
		p.addChild(p.expression3WithNot())
	} else {
		p.addChild(p.expression5())
	}
}

func (p *Parser) match() {
	t := p.pop()
	p.pushKind(treeKindMatch)
	p.addChild(t)

	p.termReq(lexer.TokenKindMatch)

	if p.isStartOfExpression3WithNot() {
		p.addChild(p.expression3WithNot())
	} else {
		p.addChild(p.expression5())
	}
}

func (p *Parser) notMatch() {
	t := p.pop()
	p.pushKind(treeKindNotMatch)
	p.addChild(t)

	p.termReq(lexer.TokenKindNot)
	p.termReq(lexer.TokenKindMatch)

	if p.isStartOfExpression3WithNot() {
		p.addChild(p.expression3WithNot())
	} else {
		p.addChild(p.expression5())
	}
}

func (p *Parser) like() {
	t := p.pop()
	p.pushKind(treeKindLike)
	p.addChild(t)

	p.addLike()
}

func (p *Parser) notLike() {
	t := p.pop()
	p.pushKind(treeKindNotLike)
	p.addChild(t)

	p.termReq(lexer.TokenKindNot)
	p.addLike()
}

func (p *Parser) addLike() {
	p.termReq(lexer.TokenKindLike)

	if p.isStartOfExpression3WithNot() {
		p.addChild(p.expression3WithNot())
	} else {
		p.addChild(p.expression5())
	}

	// apparently there is an error in the ESCAPE precedence documentation
	if p.term(lexer.TokenKindEscape) {
		if p.isStartOfExpression3WithNot() {
			p.addChild(p.expression3WithNot())
		} else {
			p.addChild(p.expression5())
		}
	}
}

func (p *Parser) parseIsnull() {
	t := p.pop()
	p.pushKind(treeKindIsnull)
	p.addChild(t)

	p.termReq(lexer.TokenKindIsnull)
}

func (p *Parser) notnull() {
	t := p.pop()
	p.pushKind(treeKindNotnull)
	p.addChild(t)

	p.termReq(lexer.TokenKindNotnull)
}

func (p *Parser) notNull() {
	t := p.pop()
	p.pushKind(treeKindNotNull)
	p.addChild(t)

	p.termReq(lexer.TokenKindNot)
	p.termReq(lexer.TokenKindNull)
}

// isStartOfExpressionAtLeast4 reports whether p.tok[0] is a start of expression of precedence at least 4.
func (p *Parser) isStartOfExpressionAtLeast4() bool {
	return p.isStartOfExpression() && !p.is(lexer.TokenKindNot)
}

// expression5 parses a expression with precedence at least 5.
func (p *Parser) expression5() *tree {
	p.push(p.expression6())

	for {
		t := p.pop()
		if p.is(lexer.TokenKindLessThan) {
			p.pushKind(treeKindLessThan)
		} else if p.is(lexer.TokenKindLessThanOrEqual) {
			p.pushKind(treeKindLessThanOrEqual)
		} else if p.is(lexer.TokenKindGreaterThan) {
			p.pushKind(treeKindGreaterThan)
		} else if p.is(lexer.TokenKindGreaterThanEqual) {
			p.pushKind(treeKindGreaterThanOrEqual)
		} else {
			return t
		}

		p.addChild(t)

		p.termReq()
		p.addChild(p.expression6())
	}
}

// expression6 parses a expression with precedence at least 6.
func (p *Parser) expression6() *tree {
	// apparently there is an error in the ESCAPE precedence documentation.

	p.push(p.expression7())
	for {
		t := p.pop()
		if p.is(lexer.TokenKindAmpersand) {
			p.pushKind(treeKindBitAnd)
		} else if p.is(lexer.TokenKindPipe) {
			p.pushKind(treeKindBitOr)
		} else if p.is(lexer.TokenKindLessThanLessThan) {
			p.pushKind(treeKindLeftShift)
		} else if p.is(lexer.TokenKindGreaterThanGreaterThan) {
			p.pushKind(treeKindRightShift)
		} else {
			return t
		}
		p.addChild(t)

		p.termReq()
		p.addChild(p.expression7())
	}
}

// expression7 parses a expression with precedence at least 7.
func (p *Parser) expression7() *tree {
	p.push(p.expression8())
	for {
		t := p.pop()
		if p.is(lexer.TokenKindPlus) {
			p.pushKind(treeKindAdd)
		} else if p.is(lexer.TokenKindMinus) {
			p.pushKind(treeKindSubtract)
		} else {
			return t
		}
		p.addChild(t)

		p.termReq()
		p.addChild(p.expression8())
	}
}

// expression8 parses a expression with precedence at least 8.
func (p *Parser) expression8() *tree {
	p.push(p.expression9())
	for {
		t := p.pop()
		if p.is(lexer.TokenKindAsterisk) {
			p.pushKind(treeKindMultiply)
		} else if p.is(lexer.TokenKindSlash) {
			p.pushKind(treeKindDivide)
		} else if p.is(lexer.TokenKindPercent) {
			p.pushKind(treeKindMod)
		} else {
			return t
		}
		p.addChild(t)

		p.termReq()
		p.addChild(p.expression9())
	}
}

// expression9 parses a expression with precedence at least 9.
func (p *Parser) expression9() *tree {
	p.push(p.expression10())
	for {
		t := p.pop()
		if p.is(lexer.TokenKindPipePipe) {
			p.pushKind(treeKindConcatenate)
		} else if p.is(lexer.TokenKindMinusGreaterThan) {
			p.pushKind(treeKindExtract1)
		} else if p.is(lexer.TokenKindMinusGreaterThanGreaterThan) {
			p.pushKind(treeKindExtract2)
		} else {
			return t
		}
		p.addChild(t)

		p.termReq()
		p.addChild(p.expression10())
	}
}

// expression10 parses a expression with precedence at least 10.
func (p *Parser) expression10() *tree {
	p.push(p.expression11())

	if !p.is(lexer.TokenKindCollate) {
		return p.pop()
	}

	t := p.pop()
	p.pushKind(treeKindCollate)
	p.addChild(t)

	p.termReq(lexer.TokenKindCollate)
	p.termKindReq(treeKindCollationName, lexer.TokenKindIdentifier)
	return p.pop()
}

// expression11 parses a expression with precedence at least 11.
func (p *Parser) expression11() *tree {
	var k treeKind
	if p.is(lexer.TokenKindTilde) {
		k = treeKindBitNot
	} else if p.is(lexer.TokenKindPlus) {
		k = treeKindPrefixPlus
	} else if p.is(lexer.TokenKindMinus) {
		k = treeKindNegate
	} else {
		return p.simpleExpression()
	}

	p.pushKind(k)
	p.termReq()
	p.addChild(p.expression11())

	return p.pop()
}

// simpleExpression parses a simple expression, that is, a expression with the highest precedence.
func (p *Parser) simpleExpression() *tree {
	if p.isLiteralValue() {
		t := newTerminal(treeKindToken, p.tok[0])
		p.advance()
		return t
	} else if p.isBindParameter() {
		t := newTerminal(treeKindBindParameter, p.tok[0])
		p.advance()
		return t
	} else if p.isSeq(lexer.TokenKindIdentifier, lexer.TokenKindLeftParen) {
		return p.functionCall()
	} else if p.isAnyOf(lexer.TokenKindIdentifier, lexer.TokenKindTemp) {
		return p.columnReference()
	} else if p.is(lexer.TokenKindLeftParen) {
		if p.isAnyOfPos(1, lexer.TokenKindSelect, lexer.TokenKindWith) {
			return p.parenSelect()
		}
		return p.parenExpression()
	} else if p.is(lexer.TokenKindCast) {
		return p.castExpression()
	} else if p.is(lexer.TokenKindNot) {
		// can only be NOT EXISTS, see expression3
		return p.notExists()
	} else if p.is(lexer.TokenKindExists) {
		return p.exists()
	} else if p.is(lexer.TokenKindCase) {
		return p.caseExpression()
	} else if p.is(lexer.TokenKindRaise) {
		return p.raise()
	} else {
		p.errorUnexpected()
		return nil
	}
}

// isStartOfExpression reports whether p.tok[0] is a start of expression.
func (p *Parser) isStartOfExpression() bool {
	if p.isLiteralValue() {
		return true
	}
	if p.isBindParameter() {
		return true
	}

	return p.isAnyOf(lexer.TokenKindIdentifier, lexer.TokenKindTemp, lexer.TokenKindTilde, lexer.TokenKindPlus,
		lexer.TokenKindMinus, lexer.TokenKindNot, lexer.TokenKindLeftParen, lexer.TokenKindCast, lexer.TokenKindExists,
		lexer.TokenKindCase, lexer.TokenKindRaise)
}

// isLiteralValue reports whether p.tok[0] is a literal value.
func (p *Parser) isLiteralValue() bool {
	if p.isAnyOf(lexer.TokenKindNumeric, lexer.TokenKindString, lexer.TokenKindBlob,
		lexer.TokenKindNull, lexer.TokenKindCurrentTime, lexer.TokenKindCurrentDate,
		lexer.TokenKindCurrentTimestamp, lexer.TokenKindRowId,
	) {
		return true
	}

	if !p.is(lexer.TokenKindIdentifier) {
		return false
	}

	lex := strings.ToLower(string(p.tok[0].Lexeme))
	return lex == "true" || lex == "false"
}

// isBindParameter reports whether p.tok[0] is a bind parameter.
func (p *Parser) isBindParameter() bool {
	return p.isAnyOf(lexer.TokenKindAtVariable, lexer.TokenKindColonVariable, lexer.TokenKindDollarVariable, lexer.TokenKindQuestionVariable)
}

// columnReference parses a column reference.
func (p *Parser) columnReference() *tree {
	p.pushKind(treeKindColumnReference)

	if p.isAnyOfPos(0, lexer.TokenKindIdentifier, lexer.TokenKindTemp) && p.isPos(1, lexer.TokenKindDot) &&
		p.isAnyOfPos(2, lexer.TokenKindIdentifier, lexer.TokenKindTemp) && p.isPos(3, lexer.TokenKindDot) {
		p.termKind(treeKindSchemaName, lexer.TokenKindIdentifier, lexer.TokenKindTemp)
		p.termReq(lexer.TokenKindDot)
		p.termKind(treeKindTableName, lexer.TokenKindIdentifier, lexer.TokenKindTemp)
		p.termReq(lexer.TokenKindDot)
		p.termKindReq(treeKindColumnName, lexer.TokenKindIdentifier, lexer.TokenKindTemp)
	} else if p.isAnyOfPos(0, lexer.TokenKindIdentifier, lexer.TokenKindTemp) && p.isPos(1, lexer.TokenKindDot) {
		p.termKind(treeKindTableName, lexer.TokenKindIdentifier, lexer.TokenKindTemp)
		p.termReq(lexer.TokenKindDot)
		p.termKindReq(treeKindColumnName, lexer.TokenKindIdentifier, lexer.TokenKindTemp)
	} else {
		p.termKindReq(treeKindColumnName, lexer.TokenKindIdentifier, lexer.TokenKindTemp)
	}

	return p.pop()
}

// functionCall parses a function call.
func (p *Parser) functionCall() *tree {
	p.pushKind(treeKindFunctionCall)

	p.termKindReq(treeKindFunctionName, lexer.TokenKindIdentifier)
	p.termReq(lexer.TokenKindLeftParen)
	p.functionArguments()
	p.termReq(lexer.TokenKindRightParen)
	p.filterClause()
	p.overClause()

	return p.pop()
}

// functionCall parses the arguments of a function call.
func (p *Parser) functionArguments() {
	p.pushChild(treeKindFunctionArguments)
	defer p.pop()

	if !p.is(lexer.TokenKindDistinct) && !p.isStartOfExpression() && !p.is(lexer.TokenKindAsterisk) {
		return
	}

	if p.term(lexer.TokenKindAsterisk) {
		return
	}

	p.term(lexer.TokenKindDistinct)
	p.expressionList()
	p.orderByClause()
}

// orderByClause parses an order by clause.
func (p *Parser) orderByClause() {
	if !p.is(lexer.TokenKindOrder) {
		return
	}

	p.pushChild(treeKindOrderByClause)
	defer p.pop()

	p.termReq(lexer.TokenKindOrder)
	p.termReq(lexer.TokenKindBy)
	p.orderingTermList()
}

func (p *Parser) orderingTermList() {
	p.list(p.orderingTerm)
}

// orderingTerm parses an ordering term.
func (p *Parser) orderingTerm() {
	p.pushChild(treeKindOrderingTerm)
	defer p.pop()

	p.expression()

	p.term(lexer.TokenKindAsc, lexer.TokenKindDesc)

	if p.term(lexer.TokenKindNulls) {
		p.termReq(lexer.TokenKindFirst, lexer.TokenKindLast)
	}
}

// filterClause parses a filter clause.
func (p *Parser) filterClause() {
	if !p.is(lexer.TokenKindFilter) {
		return
	}

	p.pushChild(treeKindFilterClause)
	defer p.pop()

	p.termReq(lexer.TokenKindFilter)
	p.termReq(lexer.TokenKindLeftParen)
	p.termReq(lexer.TokenKindWhere)
	p.expression()
	p.termReq(lexer.TokenKindRightParen)
}

// overClause parses a over clause.
func (p *Parser) overClause() {
	if !p.is(lexer.TokenKindOver) {
		return
	}

	p.pushChild(treeKindOverClause)
	defer p.pop()

	p.termReq(lexer.TokenKindOver)

	if p.is(lexer.TokenKindIdentifier) {
		p.termKind(treeKindWindowName, lexer.TokenKindIdentifier)
	} else {
		p.windowDefinition()
	}
}

// windowDefinition parses a window definition.
func (p *Parser) windowDefinition() {
	p.pushChild(treeKindWindowDefinition)
	defer p.pop()

	p.termReq(lexer.TokenKindLeftParen)

	p.termKind(treeKindWindowName, lexer.TokenKindIdentifier)
	p.partitionBy()
	p.orderByClause()
	p.frameSpec()

	p.termReq(lexer.TokenKindRightParen)
}

func (p *Parser) partitionBy() {
	if !p.is(lexer.TokenKindPartition) {
		return
	}

	p.pushChild(treeKindPartitionBy)
	defer p.pop()

	p.termReq(lexer.TokenKindPartition)
	p.termReq(lexer.TokenKindBy)
	p.expressionList()
}

// frameSpec parses a frame spec clause.
func (p *Parser) frameSpec() {
	if !p.isAnyOf(lexer.TokenKindRange, lexer.TokenKindRows, lexer.TokenKindGroups) {
		return
	}

	p.pushChild(treeKindFrameSpec)
	defer p.pop()

	p.termReq(lexer.TokenKindRange, lexer.TokenKindRows, lexer.TokenKindGroups)

	if p.is(lexer.TokenKindBetween) {
		p.frameSpecBetween()
	} else if p.is(lexer.TokenKindUnbounded) {
		p.term()
		p.termReq(lexer.TokenKindPreceding)
	} else if p.is(lexer.TokenKindCurrent) {
		p.term()
		p.termReq(lexer.TokenKindRow)
	} else if p.isStartOfExpression() {
		p.expression()
		p.termReq(lexer.TokenKindPreceding)
	} else {
		p.errorUnexpected()
	}

	if p.term(lexer.TokenKindExclude) {
		switch p.token(lexer.TokenKindNo, lexer.TokenKindCurrent, lexer.TokenKindGroup, lexer.TokenKindTies) {
		case lexer.TokenKindNo:
			p.termReq()
			p.termReq(lexer.TokenKindOthers)
		case lexer.TokenKindCurrent:
			p.termReq()
			p.termReq(lexer.TokenKindRow)
		case lexer.TokenKindGroup:
			p.termReq()
		default: //lexer.TokenKindTies
			p.termReq()
		}
	}
}

// frameSpecBetween parses the between part of a frame spec.
func (p *Parser) frameSpecBetween() {
	p.pushChild(treeKindFrameSpecBetween)
	defer p.pop()

	p.termReq(lexer.TokenKindBetween)

	if p.is(lexer.TokenKindUnbounded) {
		p.term()
		p.termReq(lexer.TokenKindPreceding)
	} else if p.is(lexer.TokenKindCurrent) {
		p.term()
		p.termReq(lexer.TokenKindRow)
	} else if p.isStartOfExpressionAtLeast4() {
		p.pushKind(treeKindExpression)
		p.addChild(p.expression4())
		p.addChild(p.pop())

		p.termReq(lexer.TokenKindPreceding, lexer.TokenKindFollowing)
	} else {
		p.errorUnexpected()
	}

	p.termReq(lexer.TokenKindAnd)

	if p.is(lexer.TokenKindUnbounded) {
		p.term()
		p.termReq(lexer.TokenKindFollowing)
	} else if p.is(lexer.TokenKindCurrent) {
		p.term()
		p.termReq(lexer.TokenKindRow)
	} else if p.isStartOfExpressionAtLeast4() {
		p.pushKind(treeKindExpression)
		p.addChild(p.expression4())
		p.addChild(p.pop())

		p.termReq(lexer.TokenKindPreceding, lexer.TokenKindFollowing)
	} else {
		p.errorUnexpected()
	}
}

func (p *Parser) parenSelect() *tree {
	p.pushKind(treeKindParenSelect)

	p.termReq(lexer.TokenKindLeftParen)
	p.selectStatement(p.withClause())
	p.termReq(lexer.TokenKindRightParen)

	return p.pop()
}

// parenExpression parses a expression enclosed in parenthesis.
func (p *Parser) parenExpression() *tree {
	p.pushKind(treeKindParenExpression)

	p.termReq(lexer.TokenKindLeftParen)
	p.expressionList()
	p.termReq(lexer.TokenKindRightParen)

	return p.pop()
}

// castExpression parses a cast expression.
func (p *Parser) castExpression() *tree {
	p.pushKind(treeKindCast)

	p.termReq(lexer.TokenKindCast)
	p.termReq(lexer.TokenKindLeftParen)
	p.expression()
	p.termReq(lexer.TokenKindAs)
	p.typeName()
	p.termReq(lexer.TokenKindRightParen)

	return p.pop()
}

// exists parses a exists expression.
func (p *Parser) exists() *tree {
	p.pushKind(treeKindExists)

	p.termReq(lexer.TokenKindExists)
	p.termReq(lexer.TokenKindLeftParen)
	p.selectStatement(p.withClause())
	p.termReq(lexer.TokenKindRightParen)

	return p.pop()
}

func (p *Parser) notExists() *tree {
	p.pushKind(treeKindNot)

	p.termReq(lexer.TokenKindNot)
	p.addChild(p.exists())

	return p.pop()
}

// caseExpression parses a case expression.
func (p *Parser) caseExpression() *tree {
	p.pushKind(treeKindCase)

	p.termReq(lexer.TokenKindCase)
	if p.isStartOfExpression() {
		p.expression()
	}

	p.when()
	for p.is(lexer.TokenKindWhen) {
		p.when()
	}
	p.caseElse()

	p.termReq(lexer.TokenKindEnd)

	return p.pop()
}

// when parses a when part of a case expression.
func (p *Parser) when() {
	p.pushChild(treeKindWhen)
	defer p.pop()

	p.termReq(lexer.TokenKindWhen)
	p.expression()
	p.termReq(lexer.TokenKindThen)
	p.expression()
}

// caseElse parses an else part of a case expression.
func (p *Parser) caseElse() {
	if !p.is(lexer.TokenKindElse) {
		return
	}

	p.pushChild(treeKindElse)
	defer p.pop()

	p.termReq(lexer.TokenKindElse)
	p.expression()
}

// raise parses a raise function call.
func (p *Parser) raise() *tree {
	p.pushKind(treeKindRaise)

	p.termReq(lexer.TokenKindRaise)
	p.termReq(lexer.TokenKindLeftParen)

	switch p.token(lexer.TokenKindIgnore, lexer.TokenKindRollback, lexer.TokenKindAbort, lexer.TokenKindFail) {
	case lexer.TokenKindIgnore:
		p.termReq()
	default:
		p.termReq()
		p.termReq(lexer.TokenKindComma)
		p.errorMessage()
	}

	p.termReq(lexer.TokenKindRightParen)

	return p.pop()
}

func (p *Parser) errorMessage() {
	p.pushChild(treeKindErrorMessage)
	defer p.pop()
	p.expression()
}

// insert parses a insert statement.
func (p *Parser) insert(withClause *tree) {
	p.pushChild(treeKindInsert)
	defer p.pop()

	if withClause != nil {
		p.addChild(withClause)
	}

	switch p.token(lexer.TokenKindInsert, lexer.TokenKindReplace) {
	case lexer.TokenKindInsert:
		p.termReq()

		if p.term(lexer.TokenKindOr) {
			p.termReq(lexer.TokenKindAbort, lexer.TokenKindFail, lexer.TokenKindIgnore, lexer.TokenKindReplace, lexer.TokenKindRollback)
		}
	default:
		p.termReq(lexer.TokenKindReplace)
	}

	p.termReq(lexer.TokenKindInto)

	if p.isAnyOfPos(0, lexer.TokenKindIdentifier, lexer.TokenKindTemp) && p.isPos(1, lexer.TokenKindDot) {
		p.termKind(treeKindSchemaName, lexer.TokenKindIdentifier, lexer.TokenKindTemp)
		p.termReq(lexer.TokenKindDot)
	}

	p.termKindReq(treeKindTableName, lexer.TokenKindIdentifier, lexer.TokenKindTemp)

	if p.term(lexer.TokenKindAs) {
		p.termKindReq(treeKindTableAlias, lexer.TokenKindIdentifier)
	}

	if p.term(lexer.TokenKindLeftParen) {
		p.columnNameList()
		p.termReq(lexer.TokenKindRightParen)
	}

	switch p.token(lexer.TokenKindValues, lexer.TokenKindWith, lexer.TokenKindSelect, lexer.TokenKindDefault) {
	case lexer.TokenKindValues:
		p.termReq()
		p.addChild(p.insertValuesList())
		p.upsertClause()
	case lexer.TokenKindWith, lexer.TokenKindSelect:
		p.selectStatement(p.withClause())
		p.upsertClause()
	default:
		p.termReq(lexer.TokenKindDefault)
		p.termReq(lexer.TokenKindValues)
	}

	p.returningClause()
}

// insertValues parses the values list of a insert.
func (p *Parser) insertValuesList() *tree {
	p.pushKind(treeKindInsertValuesList)
	p.insertValuesItemList()
	return p.pop()
}

func (p *Parser) insertValuesItemList() {
	p.list(p.insertValuesItem)
}

// insertValuesItem parses a item in a insert values list.
func (p *Parser) insertValuesItem() {
	p.pushChild(treeKindInsertValuesItem)
	defer p.pop()

	p.termReq(lexer.TokenKindLeftParen)
	p.expressionList()
	p.termReq(lexer.TokenKindRightParen)
}

// upsertClause parses a upsert clause.
func (p *Parser) upsertClause() {
	if !p.is(lexer.TokenKindOn) {
		return
	}

	p.pushChild(treeKindUpsertClause)
	defer p.pop()

	p.upsertClauseItem()
	for p.is(lexer.TokenKindOn) {
		p.upsertClauseItem()
	}
}

// upsertClauseItem parses a item of an upsert clause.
func (p *Parser) upsertClauseItem() {
	p.pushChild(treeKindUpsertClauseItem)
	defer p.pop()

	p.termReq(lexer.TokenKindOn)
	p.termReq(lexer.TokenKindConflict)

	if p.term(lexer.TokenKindLeftParen) {
		p.indexedColumnExprList()
		p.termReq(lexer.TokenKindRightParen)
		p.whereClause()
	}

	p.termReq(lexer.TokenKindDo)

	switch p.token(lexer.TokenKindNothing, lexer.TokenKindUpdate) {
	case lexer.TokenKindNothing:
		p.termReq()
	default:
		p.termReq(lexer.TokenKindUpdate)
		p.termReq(lexer.TokenKindSet)
		p.updateSetItemList()
		p.whereClause()
	}
}

func (p *Parser) updateSetItemList() {
	p.list(p.updateSetItem)
}

// updateSetItem parses a set item in a upsert or update clause.
func (p *Parser) updateSetItem() {
	p.pushChild(treeKindUpdateSetItem)
	defer p.pop()

	switch p.token(lexer.TokenKindIdentifier, lexer.TokenKindLeftParen) {
	case lexer.TokenKindIdentifier:
		p.termKind(treeKindColumnName)
	default: //lexer.TokenKindLeftParen
		p.termReq()
		p.columnNameList()
		p.termReq(lexer.TokenKindRightParen)
	}

	p.termReq(lexer.TokenKindEqual)
	p.expression()
}

func (p *Parser) with() {
	withClause := p.withClause()
	switch p.token(lexer.TokenKindDelete, lexer.TokenKindInsert, lexer.TokenKindReplace, lexer.TokenKindSelect, lexer.TokenKindUpdate) {
	case lexer.TokenKindDelete:
		p.delete(withClause)
	case lexer.TokenKindInsert, lexer.TokenKindReplace:
		p.insert(withClause)
	case lexer.TokenKindSelect:
		p.selectStatement(withClause)
	default: // lexer.TokenKindUpdate:
		p.update(withClause)
	}
}

// pragma parses a pragma statement.
func (p *Parser) pragma() {
	p.pushChild(treeKindPragma)
	defer p.pop()

	p.termReq(lexer.TokenKindPragma)

	if p.isAnyOfPos(0, lexer.TokenKindIdentifier, lexer.TokenKindTemp) && p.isPos(1, lexer.TokenKindDot) {
		p.termKind(treeKindSchemaName, lexer.TokenKindIdentifier, lexer.TokenKindTemp)
		p.termReq(lexer.TokenKindDot)
	}
	p.termKindReq(treeKindPragmaName, lexer.TokenKindIdentifier, lexer.TokenKindTemp)

	if p.term(lexer.TokenKindEqual) {
		p.pragmaValue()
	} else if p.term(lexer.TokenKindLeftParen) {
		p.pragmaValue()
		p.termReq(lexer.TokenKindRightParen)
	}
}

// pragmaValue parses a pragma value.
func (p *Parser) pragmaValue() {
	p.pushChild(treeKindPragmaValue)
	defer p.pop()

	p.term(lexer.TokenKindPlus, lexer.TokenKindMinus)

	if p.isAnyOf(lexer.TokenKindNumeric, lexer.TokenKindIdentifier, lexer.TokenKindString) || p.isKeyword() {
		p.term()
	} else {
		p.errorUnexpected()
	}
}

// reindex parses a reindex statement.
func (p *Parser) reindex() {
	p.pushChild(treeKindReindex)
	defer p.pop()

	p.termReq(lexer.TokenKindReindex)

	if p.isAnyOf(lexer.TokenKindIdentifier, lexer.TokenKindTemp) && p.isPos(1, lexer.TokenKindDot) {
		p.termKind(treeKindSchemaName)
		p.term(lexer.TokenKindDot)
		p.termKindReq(treeKindTableOrIndexName, lexer.TokenKindIdentifier)
	} else {
		p.termKind(treeKindCollationTableOrIndexName, lexer.TokenKindIdentifier)
	}
}

// release parses a release statement.
func (p *Parser) release() {
	p.pushChild(treeKindRelease)
	defer p.pop()

	p.termReq(lexer.TokenKindRelease)
	p.term(lexer.TokenKindSavepoint)
	p.termKindReq(treeKindSavepointName, lexer.TokenKindIdentifier)
}

// savepoint parses a savepoint statement.
func (p *Parser) savepoint() {
	p.pushChild(treeKindSavepoint)
	defer p.pop()

	p.termReq(lexer.TokenKindSavepoint)
	p.termKindReq(treeKindSavepointName, lexer.TokenKindIdentifier)
}

// selectStatement parses a select statement.
func (p *Parser) selectStatement(withClause *tree) {
	p.pushChild(treeKindSimpleSelect)
	defer p.pop()

	if withClause != nil {
		p.addChild(withClause)
	}

	p.selectCore()

	if p.isAnyOf(lexer.TokenKindUnion, lexer.TokenKindIntersect, lexer.TokenKindExcept) {
		p.changeTreeKind(treeKindCompoundSelect)
		for p.isAnyOf(lexer.TokenKindUnion, lexer.TokenKindIntersect, lexer.TokenKindExcept) {
			p.compoundOperator()
			p.selectCore()
		}
	}

	p.orderByClause()
	p.limitClause()
}

// selectCore parses a select core.
func (p *Parser) selectCore() {
	p.pushChild(treeKindSelectCore)
	defer p.pop()

	if p.is(lexer.TokenKindValues) {
		p.valuesClause()
		return
	}

	p.termReq(lexer.TokenKindSelect)

	p.term(lexer.TokenKindAll, lexer.TokenKindDistinct)

	p.resultColumnList()
	p.fromClause()
	p.whereClause()
	p.groupByClause()
	p.havingClause()
	p.windowClause()
}

// resultColumnList parses a list of result columns.
func (p *Parser) resultColumnList() {
	p.list(p.resultColumn)
}

// resultColumn parses a result column of a select statement.
func (p *Parser) resultColumn() {
	p.pushChild(treeKindResultColumn)
	defer p.pop()

	if p.is(lexer.TokenKindAsterisk) {
		p.term()
	} else if p.isAnyOf(lexer.TokenKindIdentifier, lexer.TokenKindTemp) && p.isPos(1, lexer.TokenKindDot) && p.isPos(2, lexer.TokenKindAsterisk) {
		p.termKind(treeKindTableName)
		p.termReq(lexer.TokenKindDot)
		p.termReq(lexer.TokenKindAsterisk)
	} else { // p.isStartOfExpression()
		p.expression()
		if p.term(lexer.TokenKindAs) {
			p.termKindReq(treeKindColumnAlias, lexer.TokenKindIdentifier)
		} else {
			p.termKind(treeKindColumnAlias, lexer.TokenKindIdentifier)
		}
	}
}

// fromClause parses a from clause.
func (p *Parser) fromClause() {
	if !p.is(lexer.TokenKindFrom) {
		return
	}

	p.pushChild(treeKindFromClause)
	defer p.pop()

	p.termReq(lexer.TokenKindFrom)
	p.joinClause()
}

// joinClause parses a join clause.
func (p *Parser) joinClause() {
	p.pushChild(treeKindJoinClause)
	defer p.pop()

	p.tableOrSubquery()

	for p.isAnyOf(lexer.TokenKindComma, lexer.TokenKindCross, lexer.TokenKindFull, lexer.TokenKindInner, lexer.TokenKindLeft,
		lexer.TokenKindNatural, lexer.TokenKindOuter, lexer.TokenKindRight, lexer.TokenKindJoin) {
		p.joinOperator()
		p.tableOrSubquery()
		p.joinConstraint()
	}
}

// joinOperator parses a join operator.
func (p *Parser) joinOperator() {
	p.pushChild(treeKindJoinOperator)
	defer p.pop()

	if p.term(lexer.TokenKindComma) {
		return
	}

	for range 3 {
		if !p.term(lexer.TokenKindCross, lexer.TokenKindFull, lexer.TokenKindInner, lexer.TokenKindLeft, lexer.TokenKindNatural,
			lexer.TokenKindOuter, lexer.TokenKindRight) {
			break
		}
	}

	p.termReq(lexer.TokenKindJoin)
}

// joinConstraint parses a join constraint.
func (p *Parser) joinConstraint() {
	if !p.isAnyOf(lexer.TokenKindOn, lexer.TokenKindUsing) {
		return
	}

	p.pushChild(treeKindJoinConstraint)
	defer p.pop()

	if p.term(lexer.TokenKindOn) {
		p.expression()
	} else if p.term(lexer.TokenKindUsing) {
		p.termReq(lexer.TokenKindLeftParen)
		p.columnNameList()
		p.termReq(lexer.TokenKindRightParen)
	}
}

// tableOrSubquery parses a table-or-subquery clause.
func (p *Parser) tableOrSubquery() {
	p.pushChild(treeKindTableOrSubquery)
	defer p.pop()

	if p.isAnyOf(lexer.TokenKindIdentifier, lexer.TokenKindTemp) {
		p.tableOrSubquery_table()
		return
	}

	p.termReq(lexer.TokenKindLeftParen)

	switch p.token(lexer.TokenKindWith, lexer.TokenKindSelect, lexer.TokenKindIdentifier, lexer.TokenKindTemp, lexer.TokenKindLeftParen) {
	case lexer.TokenKindWith, lexer.TokenKindSelect:
		p.selectStatement(p.withClause())

		p.termReq(lexer.TokenKindRightParen)

		if p.term(lexer.TokenKindAs) {
			p.termKindReq(treeKindTableAlias, lexer.TokenKindIdentifier)
		} else {
			p.termKind(treeKindTableAlias, lexer.TokenKindIdentifier)
		}
	case lexer.TokenKindIdentifier, lexer.TokenKindTemp, lexer.TokenKindLeftParen:
		p.joinClause()
		p.termReq(lexer.TokenKindRightParen)
	}
}

// tableOrSubquery_table parses a table-or-subquery that is a table.
func (p *Parser) tableOrSubquery_table() {
	if p.isAnyOf(lexer.TokenKindIdentifier, lexer.TokenKindTemp) && p.isPos(1, lexer.TokenKindDot) {
		p.termKind(treeKindSchemaName)
		p.termReq(lexer.TokenKindDot)
	}

	if p.isPos(1, lexer.TokenKindLeftParen) {
		p.termKindReq(treeKindTableFunctionName, lexer.TokenKindIdentifier, lexer.TokenKindTemp)

		p.termReq(lexer.TokenKindLeftParen)
		p.expressionList()
		p.termReq(lexer.TokenKindRightParen)

		if p.term(lexer.TokenKindAs) {
			p.termKindReq(treeKindTableAlias, lexer.TokenKindIdentifier)
		} else {
			p.termKind(treeKindTableAlias, lexer.TokenKindIdentifier)
		}
		return
	}

	p.termKindReq(treeKindTableName, lexer.TokenKindIdentifier, lexer.TokenKindTemp)

	if p.term(lexer.TokenKindAs) {
		p.termKindReq(treeKindTableAlias, lexer.TokenKindIdentifier)
	} else {
		p.termKind(treeKindTableAlias, lexer.TokenKindIdentifier)
	}

	if p.term(lexer.TokenKindIndexed) {
		p.termReq(lexer.TokenKindBy)
		p.termKindReq(treeKindIndexName, lexer.TokenKindIdentifier)
	} else if p.term(lexer.TokenKindNot) {
		p.termReq(lexer.TokenKindIndexed)
	}
}

// groupByClause parses a group by clause.
func (p *Parser) groupByClause() {
	if !p.is(lexer.TokenKindGroup) {
		return
	}

	p.pushChild(treeKindGroupByClause)
	defer p.pop()

	p.termReq(lexer.TokenKindGroup)
	p.termReq(lexer.TokenKindBy)
	p.expressionList()
}

// havingClause parses a having clause.
func (p *Parser) havingClause() {
	if !p.is(lexer.TokenKindHaving) {
		return
	}

	p.pushChild(treeKindHavingClause)
	defer p.pop()

	p.termReq(lexer.TokenKindHaving)
	p.expression()
}

// windowClause parses a window clause.
func (p *Parser) windowClause() {
	if !p.is(lexer.TokenKindWindow) {
		return
	}

	p.pushChild(treeKindWindowClause)
	defer p.pop()

	p.termReq(lexer.TokenKindWindow)
	p.windowClauseItemList()
}

func (p *Parser) windowClauseItemList() {
	p.list(p.windowClauseItem)
}

// windowClauseItem parses a window declaration.
func (p *Parser) windowClauseItem() {
	p.pushChild(treeKindWindowClauseItem)
	defer p.pop()

	p.termKindReq(treeKindWindowName, lexer.TokenKindIdentifier)
	p.termReq(lexer.TokenKindAs)
	p.windowDefinition()
}

// valuesClause parses a values clause.
func (p *Parser) valuesClause() {
	p.pushChild(treeKindValuesClause)
	defer p.pop()

	p.termReq(lexer.TokenKindValues)
	p.valuesItemList()
}

func (p *Parser) valuesItemList() {
	p.list(p.valuesItem)
}

// valuesItem parses a item of a values clause.
func (p *Parser) valuesItem() {
	p.pushChild(treeKindValuesItem)
	defer p.pop()

	p.termReq(lexer.TokenKindLeftParen)
	p.expressionList()
	p.termReq(lexer.TokenKindRightParen)
}

// compoundOperator parses a item of a compound operator.
func (p *Parser) compoundOperator() {
	p.pushChild(treeKindCompoundOperator)
	defer p.pop()

	switch p.token(lexer.TokenKindUnion, lexer.TokenKindIntersect, lexer.TokenKindExcept) {
	case lexer.TokenKindUnion:
		p.termReq()
		p.term(lexer.TokenKindAll)
	default: // lexer.TokenKindIntersect, lexer.TokenKindExcept
		p.termReq()
	}
}

// limitClause parses a limit clause.
func (p *Parser) limitClause() {
	if !p.is(lexer.TokenKindLimit) {
		return
	}

	p.pushChild(treeKindLimitClause)
	defer p.pop()

	p.termReq(lexer.TokenKindLimit)
	p.expression()

	if p.term(lexer.TokenKindOffset, lexer.TokenKindComma) {
		p.expression()
	}
}

// update parses a update statement.
func (p *Parser) update(withClause *tree) {
	p.pushChild(treeKindUpdate)
	defer p.pop()

	if withClause != nil {
		p.addChild(withClause)
	}

	p.termReq(lexer.TokenKindUpdate)

	if p.term(lexer.TokenKindOr) {
		p.termReq(lexer.TokenKindAbort, lexer.TokenKindFail, lexer.TokenKindIgnore, lexer.TokenKindReplace, lexer.TokenKindRollback)
	}

	p.qualifiedTableName()

	p.termReq(lexer.TokenKindSet)
	p.updateSetItemList()
	p.fromClause()
	p.whereClause()
	p.returningClause()
	p.orderByClause()
	p.limitClause()
}

// vacuum parses a vacuum statement.
func (p *Parser) vacuum() {
	p.pushChild(treeKindVacuum)
	defer p.pop()

	p.termReq(lexer.TokenKindVacuum)
	p.termKind(treeKindSchemaName, lexer.TokenKindIdentifier, lexer.TokenKindTemp)

	if p.term(lexer.TokenKindInto) {
		p.pushKind(treeKindFileName)
		p.expression()
		p.addChild(p.pop())
	}
}

func (p *Parser) list(item func()) {
	p.pushChild(treeKindCommaList)
	defer p.pop()

	item()
	for p.term(lexer.TokenKindComma) {
		item()
	}
}

func (p *Parser) pushChild(k treeKind) {
	t := newNonTerminal(k)
	p.addChild(t)
	p.push(t)
}

func (p *Parser) push(t *tree) {
	p.treeStack = append(p.treeStack, t)
}

func (p *Parser) pushKind(k treeKind) {
	p.push(newNonTerminal(k))
}

// changeTreeKind sets to k the kind of the parse tree at top of treeStack.
func (p *Parser) changeTreeKind(k treeKind) {
	p.treeStack[len(p.treeStack)-1].kind = k
}

func (p *Parser) addChild(t *tree) {
	p.treeStack[len(p.treeStack)-1].addChild(t)
}

func (p *Parser) pop() *tree {
	t := p.treeStack[len(p.treeStack)-1]
	p.treeStack = p.treeStack[:len(p.treeStack)-1]
	return t
}

func (p *Parser) is(k lexer.TokenKind) bool {
	return p.isPos(0, k)
}

func (p *Parser) isPos(pos int, k lexer.TokenKind) bool {
	return p.tok[pos].Kind == k
}

func (p *Parser) isSeq(k0, k1 lexer.TokenKind, ks ...lexer.TokenKind) bool {
	if !p.isPos(0, k0) {
		return false
	}
	if !p.isPos(1, k1) {
		return false
	}
	for i := range ks {
		if !p.isPos(i+2, ks[i]) {
			return false
		}
	}
	return true
}

func (p *Parser) isAnyOf(k0, k1 lexer.TokenKind, ks ...lexer.TokenKind) bool {
	return p.isAnyOfPos(0, k0, k1, ks...)
}

func (p *Parser) isAnyOfPos(pos int, k0, k1 lexer.TokenKind, ks ...lexer.TokenKind) bool {
	if p.tok[pos].Kind == k0 || p.tok[pos].Kind == k1 {
		return true
	}
	return slices.Contains(ks, p.tok[pos].Kind)
}

func (p *Parser) isKeyword() bool {
	return p.tok[0].Kind.IsKeyword()
}

func (p *Parser) term(tokKinds ...lexer.TokenKind) bool {
	return p.termKind(treeKindToken, tokKinds...)
}

func (p *Parser) termKind(treeKind treeKind, tokKinds ...lexer.TokenKind) bool {
	if len(tokKinds) > 0 && !slices.Contains(tokKinds, p.tok[0].Kind) {
		return false
	}
	t := newTerminal(treeKind, p.tok[0])
	p.addChild(t)
	p.advance()
	return true
}

func (p *Parser) termReq(tokKinds ...lexer.TokenKind) {
	p.termKindReq(treeKindToken, tokKinds...)
}

func (p *Parser) termKindReq(treeKind treeKind, tokKinds ...lexer.TokenKind) {
	if len(tokKinds) > 0 {
		p.token(tokKinds[0], tokKinds[1:]...)
	}
	t := newTerminal(treeKind, p.tok[0])
	p.addChild(t)
	p.advance()
}

func (p *Parser) token(k lexer.TokenKind, ks ...lexer.TokenKind) lexer.TokenKind {
	return p.tokenPos(0, k, ks...)
}

func (p *Parser) tokenPos(pos int, k lexer.TokenKind, ks ...lexer.TokenKind) lexer.TokenKind {
	if p.tok[pos].Kind != k && !slices.Contains(ks, p.tok[pos].Kind) {
		panic(&syntaxError{expected: append([]lexer.TokenKind{k}, ks...), got: p.tok[pos]})
	}
	return p.tok[pos].Kind
}

// advance advances the lexer and put the next comments in p.comments
// and the token after the comments in p.tok.
func (p *Parser) advance() {
	var tok *lexer.Token
	var comments []*lexer.Token
	var err error
	for {
		tok, err = p.l.Next()
		if err != nil {
			panic(err)
		}
		if tok.Kind == lexer.TokenKindSQLComment || tok.Kind == lexer.TokenKindCComment {
			comments = append(comments, tok)
		} else if tok.Kind != lexer.TokenKindWhiteSpace {
			if len(comments) > 0 {
				p.comments[tok] = comments
			}
			copy(p.tok[:], p.tok[1:])
			p.tok[len(p.tok)-1] = tok
			break
		}
	}
}
