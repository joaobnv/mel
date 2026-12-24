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
	"github.com/joaobnv/mel/sqlite/v3_46_1/token"
)

type syntaxError struct {
	msg      string
	expected []token.Kind
	got      *token.Token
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
	comments map[*token.Token][]*token.Token
	// tok contains the current look ahead tokens.
	tok [4]*token.Token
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
func (p *Parser) SQLStatement() (c *tree, comments map[*token.Token][]*token.Token) {
	comments = make(map[*token.Token][]*token.Token)
	p.comments = comments

	if p.tok[0] == nil {
		p.advance()
		p.advance()
		p.advance()
		p.advance()
	}

	p.pushKind(treeKindSQLStatement)

	var explain bool
	if p.isSeq(token.KindExplain, token.KindQuery) {
		p.pushKind(treeKindExplainQueryPlan)
		p.termReq(token.KindExplain)
		p.termReq(token.KindQuery)
		p.termReq(token.KindPlan)
		explain = true
	} else if p.is(token.KindExplain) {
		p.pushKind(treeKindExplain)
		p.termReq(token.KindExplain)
		explain = true
	}

	switch p.tok[0].Kind {
	case token.KindAlter:
		p.alterTable()
	case token.KindAnalyze:
		p.analyze()
	case token.KindAttach:
		p.attach()
	case token.KindBegin:
		p.begin()
	case token.KindCommit, token.KindEnd:
		p.commit()
	case token.KindRollback:
		p.rollback()
	case token.KindCreate:
		p.create()
	case token.KindDelete:
		p.delete(nil)
	case token.KindDetach:
		p.detach()
	case token.KindDrop:
		p.drop()
	case token.KindInsert, token.KindReplace:
		p.insert(nil)
	case token.KindWith:
		p.with()
	case token.KindPragma:
		p.pragma()
	case token.KindReindex:
		p.reindex()
	case token.KindRelease:
		p.release()
	case token.KindSavepoint:
		p.savepoint()
	case token.KindSelect, token.KindValues:
		p.selectStatement(nil)
	case token.KindUpdate:
		p.update(nil)
	case token.KindVacuum:
		p.vacuum()
	default:
		p.errorUnexpected()
	}

	if explain {
		p.addChild(p.pop())
	}

	p.term(token.KindSemicolon, token.KindEOF)

	p.comments = nil
	return p.pop(), comments
}

// alterTable parses a alter table statement.
func (p *Parser) alterTable() {
	p.pushChild(treeKindAlterTable)
	defer p.pop()

	p.termReq(token.KindAlter)
	p.termReq(token.KindTable)

	if p.isSeq(token.KindIdentifier, token.KindDot) {
		p.termKind(treeKindSchemaName, token.KindIdentifier)
		p.termReq(token.KindDot)
	}

	p.termKindReq(treeKindTableName, token.KindIdentifier)

	switch p.token(token.KindRename, token.KindAdd, token.KindDrop) {
	case token.KindRename:
		switch p.tokenPos(1, token.KindTo, token.KindColumn, token.KindIdentifier) {
		case token.KindTo:
			p.alterTableRenameTo()
		default:
			p.alterTableRenameColumn()
		}
	case token.KindAdd:
		p.alterTableAddColumn()
	case token.KindDrop:
		p.alterTableDropColumn()
	}
}

func (p *Parser) alterTableRenameTo() {
	p.pushChild(treeKindRenameTo)
	defer p.pop()

	p.termReq(token.KindRename)
	p.termReq(token.KindTo)
	p.termKindReq(treeKindTableName, token.KindIdentifier)
}

func (p *Parser) alterTableRenameColumn() {
	p.pushChild(treeKindRenameColumn)
	defer p.pop()

	p.termReq(token.KindRename)
	p.term(token.KindColumn)
	p.termKindReq(treeKindColumnName, token.KindIdentifier)
	p.termReq(token.KindTo)
	p.termKindReq(treeKindColumnName, token.KindIdentifier)
}

func (p *Parser) alterTableAddColumn() {
	p.pushChild(treeKindAddColumn)
	defer p.pop()

	p.termReq(token.KindAdd)
	p.term(token.KindColumn)
	p.token(token.KindIdentifier)
	p.columnDefinition()
}

func (p *Parser) alterTableDropColumn() {
	p.pushChild(treeKindDropColumn)
	defer p.pop()

	p.termReq(token.KindDrop)
	p.term(token.KindColumn)
	p.termKindReq(treeKindColumnName, token.KindIdentifier)
}

func (p *Parser) columnDefinitionList() {
	p.pushChild(treeKindCommaList)
	defer p.pop()

	p.columnDefinition()
	for p.isSeq(token.KindComma, token.KindIdentifier) {
		p.term(token.KindComma)
		p.columnDefinition()
	}
}

// columnDefinition parses a column definition.
func (p *Parser) columnDefinition() {
	p.pushChild(treeKindColumnDefinition)
	defer p.pop()

	p.termKindReq(treeKindColumnName, token.KindIdentifier)

	if p.is(token.KindIdentifier) {
		p.typeName()
	}

	for p.isAnyOf(token.KindConstraint, token.KindPrimary, token.KindNot, token.KindUnique, token.KindCheck,
		token.KindDefault, token.KindCollate, token.KindReferences, token.KindGenerated, token.KindAs) {
		p.columnConstraint()
	}
}

// typeName parses a type name.
func (p *Parser) typeName() {
	p.pushChild(treeKindTypeName)
	defer p.pop()

	p.termReq(token.KindIdentifier)
	p.term(token.KindIdentifier)

	if !p.term(token.KindLeftParen) {
		return
	}

	p.signedNumber()

	if p.term(token.KindRightParen) {
		return
	}

	p.termReq(token.KindComma)
	p.signedNumber()
	p.termReq(token.KindRightParen)
}

func (p *Parser) signedNumber() {
	p.term(token.KindMinus, token.KindPlus)
	p.termReq(token.KindNumeric)
}

// columnConstraint parses a column constraint.
func (p *Parser) columnConstraint() {
	p.pushChild(treeKindColumnConstraint)
	defer p.pop()

	if p.term(token.KindConstraint) {
		p.termKindReq(treeKindConstraintName, token.KindIdentifier)
	}

	switch p.token(token.KindPrimary, token.KindNot, token.KindUnique, token.KindCheck, token.KindDefault,
		token.KindCollate, token.KindReferences, token.KindGenerated, token.KindAs) {
	case token.KindPrimary:
		p.primaryKeyColumnConstraint()
	case token.KindNot:
		p.notNullColumnConstraint()
	case token.KindUnique:
		p.uniqueColumnConstraint()
	case token.KindCheck:
		p.checkColumnConstraint()
	case token.KindDefault:
		p.defaultColumnConstraint()
	case token.KindCollate:
		p.collateColumnConstraint()
	case token.KindReferences:
		p.foreignKeyColumnConstraint()
	case token.KindGenerated, token.KindAs:
		p.generatedColumnConstraint()
	}
}

// primaryKeyColumnConstraint parses a primary key column constraint clause.
func (p *Parser) primaryKeyColumnConstraint() {
	p.pushChild(treeKindPrimaryKeyColumnConstraint)
	defer p.pop()

	p.termReq(token.KindPrimary)
	p.termReq(token.KindKey)
	p.term(token.KindAsc, token.KindDesc)
	p.conflictClause()
	p.term(token.KindAutoincrement)
}

// notNullColumnConstraint parses a not null column constraint clause.
func (p *Parser) notNullColumnConstraint() {
	p.pushChild(treeKindNotNullColumnConstraint)
	defer p.pop()

	p.termReq(token.KindNot)
	p.termReq(token.KindNull)
	p.conflictClause()
}

// uniqueColumnConstraint parses a unique column constraint clause.
func (p *Parser) uniqueColumnConstraint() {
	p.pushChild(treeKindUniqueColumnConstraint)
	defer p.pop()

	p.termReq(token.KindUnique)
	p.conflictClause()
}

// checkColumnConstraint parses a check column constraint clause.
func (p *Parser) checkColumnConstraint() {
	p.pushChild(treeKindCheckColumnConstraint)
	defer p.pop()

	p.termReq(token.KindCheck)
	p.termReq(token.KindLeftParen)
	p.expression()
	p.termReq(token.KindRightParen)
}

// defaultColumnConstraint parses a default column constraint clause.
func (p *Parser) defaultColumnConstraint() {
	p.pushChild(treeKindDefaultColumnConstraint)
	defer p.pop()

	p.termReq(token.KindDefault)

	if p.term(token.KindLeftParen) {
		p.expression()
		p.termReq(token.KindRightParen)
	} else if p.isLiteralValue() {
		p.termReq()
	} else { // note that a numeric token is a literal value
		p.token(token.KindPlus, token.KindMinus)
		p.signedNumber()
	}
}

// collateColumnConstraint parses a collate column constraint clause.
func (p *Parser) collateColumnConstraint() {
	p.pushChild(treeKindCollateColumnConstraint)
	defer p.pop()

	p.termReq(token.KindCollate)
	p.termKindReq(treeKindCollationName, token.KindIdentifier)
}

// generatedColumnConstraint parses a generated column constraint clause.
func (p *Parser) generatedColumnConstraint() {
	p.pushChild(treeKindGeneratedColumnConstraint)
	defer p.pop()

	if p.term(token.KindGenerated) {
		p.termReq(token.KindAlways)
	}

	p.termReq(token.KindAs)
	p.termReq(token.KindLeftParen)
	p.expression()
	p.termReq(token.KindRightParen)
	p.term(token.KindStored, token.KindVirtual)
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

	p.termReq(token.KindReferences)
	p.termKindReq(treeKindTableName, token.KindIdentifier)

	if p.term(token.KindLeftParen) {
		p.columnNameList()
		p.termReq(token.KindRightParen)
	}

	if !p.isAnyOf(token.KindOn, token.KindMatch, token.KindDeferrable, token.KindNot) {
		return
	}
	for p.isAnyOf(token.KindOn, token.KindMatch) {
		switch p.token(token.KindOn, token.KindMatch) {
		case token.KindOn:
			p.foreignKeyOn()
		case token.KindMatch:
			p.foreignKeyMatch()
		}
	}

	if !p.isAnyOf(token.KindDeferrable, token.KindNot) {
		return
	}

	p.term(token.KindNot)
	p.termReq(token.KindDeferrable)

	if p.term(token.KindInitially) {
		p.termReq(token.KindDeferred, token.KindImmediate)
	}
}

func (p *Parser) foreignKeyOn() {
	p.termReq(token.KindOn)
	p.termReq(token.KindDelete, token.KindUpdate)

	switch p.token(token.KindSet, token.KindCascade, token.KindRestrict, token.KindNo) {
	case token.KindSet:
		p.termReq(token.KindSet)
		p.termReq(token.KindNull, token.KindDefault)
	case token.KindCascade:
		p.termReq(token.KindCascade)
	case token.KindRestrict:
		p.termReq(token.KindRestrict)
	case token.KindNo:
		p.termReq(token.KindNo)
		p.termReq(token.KindAction)
	}
}

func (p *Parser) foreignKeyMatch() {
	p.termReq(token.KindMatch)
	p.termReq(token.KindIdentifier)
}

// conflictClause parses a conflict clause.
func (p *Parser) conflictClause() {
	if !p.is(token.KindOn) {
		return
	}

	p.pushChild(treeKindConflictClause)
	defer p.pop()

	p.termReq(token.KindOn)
	p.termReq(token.KindConflict)
	p.termReq(token.KindRollback, token.KindAbort, token.KindFail, token.KindIgnore, token.KindReplace)
}

// analyze parses a analyze statement.
func (p *Parser) analyze() {
	p.pushChild(treeKindAnalyze)
	defer p.pop()

	p.termReq(token.KindAnalyze)

	if p.isSeq(token.KindIdentifier, token.KindDot) {
		p.termKindReq(treeKindSchemaName, token.KindIdentifier)
		p.termReq(token.KindDot)
		p.termKindReq(treeKindTableOrIndexName, token.KindIdentifier)
	} else {
		p.termKindReq(treeKindSchemaIndexOrTableName, token.KindIdentifier)
	}
}

// attach parses a attach statement.
func (p *Parser) attach() {
	p.pushChild(treeKindAttach)
	defer p.pop()

	p.termReq(token.KindAttach)
	p.term(token.KindDatabase)
	p.expression()
	p.termReq(token.KindAs)
	p.termKindReq(treeKindSchemaName, token.KindIdentifier)
}

// begin parses a begin statement.
func (p *Parser) begin() {
	p.pushChild(treeKindBegin)
	defer p.pop()

	p.termReq(token.KindBegin)
	p.term(token.KindDeferred, token.KindImmediate, token.KindExclusive)
	p.term(token.KindTransaction)
}

// commit parses a commit statement.
func (p *Parser) commit() {
	p.pushChild(treeKindCommit)
	defer p.pop()

	p.termReq(token.KindCommit, token.KindEnd)
	p.term(token.KindTransaction)
}

// rollback parses a rollback statement.
func (p *Parser) rollback() {
	p.pushChild(treeKindRollback)
	defer p.pop()

	p.termReq(token.KindRollback)
	p.term(token.KindTransaction)

	if p.term(token.KindTo) {
		p.term(token.KindSavepoint)
		p.termKindReq(treeKindSavepointName, token.KindIdentifier)
	}
}

func (p *Parser) create() {
	if p.isSeq(token.KindCreate, token.KindIndex) || p.isSeq(token.KindCreate, token.KindUnique) {
		p.createIndex()
	} else if p.isSeq(token.KindCreate, token.KindTable) {
		p.createTable()
	} else if p.isSeq(token.KindCreate, token.KindTrigger) {
		p.createTrigger()
	} else if p.isSeq(token.KindCreate, token.KindView) {
		p.createView()
	} else if p.isSeq(token.KindCreate, token.KindTemp) || p.isSeq(token.KindCreate, token.KindTemporary) {
		if p.isPos(2, token.KindTable) {
			p.createTable()
		} else if p.isPos(2, token.KindTrigger) {
			p.createTrigger()
		} else if p.isPos(2, token.KindView) {
			p.createView()
		}
	} else { // if p.isSeq(token.KindCreate, token.KindVirtual)
		p.createVirtualTable()
	}
}

// createIndex parses a create index statement.
func (p *Parser) createIndex() {
	p.pushChild(treeKindCreateIndex)
	defer p.pop()

	p.termReq(token.KindCreate)
	p.term(token.KindUnique)
	p.termReq(token.KindIndex)

	if p.term(token.KindIf) {
		p.termReq(token.KindNot)
		p.termReq(token.KindExists)
	}

	if p.isSeq(token.KindIdentifier, token.KindDot) {
		p.termKind(treeKindSchemaName, token.KindIdentifier)
		p.termReq(token.KindDot)
	}
	p.termKindReq(treeKindIndexName, token.KindIdentifier)

	p.termReq(token.KindOn)
	p.termKindReq(treeKindTableName, token.KindIdentifier)

	p.termReq(token.KindLeftParen)
	p.indexedColumnExprList()
	p.termReq(token.KindRightParen)

	if p.term(token.KindWhere) {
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

	p.termKindReq(treeKindColumnName, token.KindIdentifier)

	if p.term(token.KindCollate) {
		p.termKind(treeKindCollationName, token.KindIdentifier)
	}

	p.term(token.KindAsc, token.KindDesc)
}

func (p *Parser) indexedColumnExprList() {
	p.list(p.indexedColumnExpr)
}

func (p *Parser) indexedColumnExpr() {
	p.pushChild(treeKindIndexedColumn)
	defer p.pop()

	// the collate part is handled by the expression parser
	p.expression()
	p.term(token.KindAsc, token.KindDesc)
}

// createTable parses a create table statement.
func (p *Parser) createTable() {
	p.pushChild(treeKindCreateTable)
	defer p.pop()

	p.termReq(token.KindCreate)
	p.term(token.KindTemp, token.KindTemporary)
	p.termReq(token.KindTable)

	if p.term(token.KindIf) {
		p.termReq(token.KindNot)
		p.termReq(token.KindExists)
	}

	if p.isSeq(token.KindIdentifier, token.KindDot) {
		p.termKind(treeKindSchemaName, token.KindIdentifier)
		p.termReq(token.KindDot)
	} else if p.isSeq(token.KindTemp, token.KindDot) {
		p.termKind(treeKindSchemaName, token.KindTemp)
		p.termReq(token.KindDot)
	}

	p.termKindReq(treeKindTableName, token.KindIdentifier)

	switch p.token(token.KindLeftParen, token.KindAs) {
	case token.KindLeftParen:
		p.createTableColumns()
	case token.KindAs:
		p.createTableSelect()
	}
}

func (p *Parser) createTableColumns() {
	p.termReq(token.KindLeftParen)
	p.columnDefinitionList()

	if p.term(token.KindComma) {
		p.tableConstraintList()
	}

	p.termReq(token.KindRightParen)
	p.tableOptions()
}

func (p *Parser) createTableSelect() {
	p.termReq(token.KindAs)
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

	if p.term(token.KindConstraint) {
		p.termKindReq(treeKindConstraintName, token.KindIdentifier)
	}

	switch p.token(token.KindPrimary, token.KindUnique, token.KindCheck, token.KindForeign) {
	case token.KindPrimary:
		p.primaryKeyTableConstraint()
	case token.KindUnique:
		p.uniqueTableConstraint()
	case token.KindCheck:
		p.checkTableConstraint()
	case token.KindForeign:
		p.foreignKeyTableConstraint()
	}
}

// primaryKeyTableConstraint parses a primary key table constraint clause.
func (p *Parser) primaryKeyTableConstraint() {
	p.pushChild(treeKindPrimaryKeyTableConstraint)
	defer p.pop()

	p.termReq(token.KindPrimary)
	p.termReq(token.KindKey)
	p.termReq(token.KindLeftParen)
	p.indexedColumnList()
	p.termReq(token.KindRightParen)
	p.conflictClause()
}

// uniqueTableConstraint parses a unique table constraint clause.
func (p *Parser) uniqueTableConstraint() {
	p.pushChild(treeKindUniqueTableConstraint)
	defer p.pop()

	p.termReq(token.KindUnique)
	p.termReq(token.KindLeftParen)
	p.indexedColumnList()
	p.termReq(token.KindRightParen)
	p.conflictClause()
}

// checkTableConstraint parses a check table constraint clause.
func (p *Parser) checkTableConstraint() {
	p.pushChild(treeKindCheckTableConstraint)
	defer p.pop()

	p.termReq(token.KindCheck)
	p.termReq(token.KindLeftParen)
	p.expression()
	p.termReq(token.KindRightParen)
}

// foreignKeyTableConstraint parses a foreign key table constraint clause.
func (p *Parser) foreignKeyTableConstraint() {
	p.pushChild(treeKindForeignKeyTableConstraint)
	defer p.pop()

	p.termReq(token.KindForeign)
	p.termReq(token.KindKey)
	p.termReq(token.KindLeftParen)
	p.columnNameList()
	p.termReq(token.KindRightParen)
	p.foreignKeyClause()
}

// tableOptions parses a table options clause.
func (p *Parser) tableOptions() {
	if !p.isAnyOf(token.KindWithout, token.KindStrict) {
		return
	}

	p.list(p.tableOption)
}

// tableOption parses a table option.
func (p *Parser) tableOption() {
	p.pushChild(treeKindTableOption)
	defer p.pop()

	switch p.token(token.KindWithout, token.KindStrict) {
	case token.KindWithout:
		p.term()
		p.termReq(token.KindRowId)
	case token.KindStrict:
		p.term()
	}
}

// columnNameList parses a list of column names.
func (p *Parser) columnNameList() {
	p.list(func() { p.termKindReq(treeKindColumnName, token.KindIdentifier) })
}

// createTrigger parses a create trigger statement.
func (p *Parser) createTrigger() {
	p.pushChild(treeKindCreateTrigger)
	defer p.pop()

	p.termReq(token.KindCreate)
	p.term(token.KindTemp, token.KindTemporary)
	p.termReq(token.KindTrigger)

	if p.term(token.KindIf) {
		p.termReq(token.KindNot)
		p.termReq(token.KindExists)
	}

	if p.isAnyOf(token.KindIdentifier, token.KindTemp) && p.isPos(1, token.KindDot) {
		p.termKind(treeKindSchemaName)
		p.termReq(token.KindDot)
	}
	p.termKindReq(treeKindTriggerName, token.KindIdentifier)

	if p.isAnyOf(token.KindBefore, token.KindAfter) {
		p.term()
	} else if p.is(token.KindInstead) {
		p.term()
		p.termReq(token.KindOf)
	}

	switch p.token(token.KindDelete, token.KindInsert, token.KindUpdate) {
	case token.KindDelete, token.KindInsert:
		p.term()
	case token.KindUpdate:
		p.term()
		if p.term(token.KindOf) {
			p.columnNameList()
		}
	}

	p.termReq(token.KindOn)
	p.termKindReq(treeKindTableName, token.KindIdentifier)

	if p.term(token.KindFor) {
		p.termReq(token.KindEach)
		p.termReq(token.KindRow)
	}

	if p.term(token.KindWhen) {
		p.expression()
	}

	p.triggerBody()
}

// triggerBody parses the body of a create trigger statement.
func (p *Parser) triggerBody() {
	p.pushChild(treeKindTriggerBody)
	defer p.pop()

	p.termReq(token.KindBegin)

	for {
		withClause := p.withClause()
		switch p.token(token.KindDelete, token.KindInsert, token.KindSelect, token.KindUpdate) {
		case token.KindDelete:
			p.delete(withClause)
		case token.KindInsert:
			p.insert(withClause)
		case token.KindSelect:
			p.selectStatement(withClause)
		case token.KindUpdate:
			p.update(withClause)
		}

		p.termReq(token.KindSemicolon)

		if p.is(token.KindEnd) {
			break
		}
	}

	p.termReq(token.KindEnd)
}

// createView parses a create view statement.
func (p *Parser) createView() {
	p.pushChild(treeKindCreateView)
	defer p.pop()

	p.termReq(token.KindCreate)
	p.term(token.KindTemp, token.KindTemporary)
	p.termReq(token.KindView)

	if p.term(token.KindIf) {
		p.termReq(token.KindNot)
		p.termReq(token.KindExists)
	}

	if p.isAnyOf(token.KindIdentifier, token.KindTemp) && p.isPos(1, token.KindDot) {
		p.termKind(treeKindSchemaName)
		p.termReq(token.KindDot)
	}
	p.termKindReq(treeKindViewName, token.KindIdentifier)

	if p.term(token.KindLeftParen) {
		p.columnNameList()
		p.termReq(token.KindRightParen)
	}

	p.termReq(token.KindAs)
	p.selectStatement(p.withClause())
}

// createVirtualTable parses a create virtual table statement.
func (p *Parser) createVirtualTable() {
	p.pushChild(treeKindCreateVirtualTable)
	defer p.pop()

	p.termReq(token.KindCreate)
	p.termReq(token.KindVirtual)
	p.termReq(token.KindTable)

	if p.term(token.KindIf) {
		p.termReq(token.KindNot)
		p.termReq(token.KindExists)
	}

	if p.isAnyOf(token.KindIdentifier, token.KindTemp) && p.isPos(1, token.KindDot) {
		p.termKind(treeKindSchemaName)
		p.termReq(token.KindDot)
	}
	p.termKindReq(treeKindTableName, token.KindIdentifier)

	p.termReq(token.KindUsing)
	p.termKindReq(treeKindModuleName, token.KindIdentifier)

	if p.term(token.KindLeftParen) {
		p.moduleArgumentList()
		p.termReq(token.KindRightParen)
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
		if p.term(token.KindLeftParen) {
			found = true
			p.moduleArgumentInner()
			p.termReq(token.KindRightParen)
		} else if p.isAnyOf(token.KindComma, token.KindRightParen) {
			if found {
				break
			} else {
				p.errorUnexpected()
			}
		} else if p.is(token.KindEOF) {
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
		if p.term(token.KindLeftParen) {
			p.moduleArgumentInner()
			p.termReq(token.KindRightParen)
		} else if p.is(token.KindRightParen) {
			break
		} else if p.is(token.KindEOF) {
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

	p.termReq(token.KindDelete)
	p.termReq(token.KindFrom)
	p.qualifiedTableName()
	p.whereClause()
	p.returningClause()
	p.orderByClause()
	p.limitClause()
}

// withClause parses a with clause.
func (p *Parser) withClause() *tree {
	if !p.is(token.KindWith) {
		return nil
	}

	p.pushKind(treeKindWithClause)

	p.termReq(token.KindWith)
	p.term(token.KindRecursive)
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

	p.termKindReq(treeKindTableName, token.KindIdentifier)

	if p.term(token.KindLeftParen) {
		p.columnNameList()
		p.termReq(token.KindRightParen)
	}

	p.termReq(token.KindAs)
	if p.term(token.KindNot) {
		p.termReq(token.KindMaterialized)
	} else {
		p.term(token.KindMaterialized)
	}

	p.termReq(token.KindLeftParen)
	p.selectStatement(p.withClause())
	p.termReq(token.KindRightParen)
}

// qualifiedTableName parses a qualified table name.
func (p *Parser) qualifiedTableName() {
	p.pushChild(treeKindQualifiedTableName)
	defer p.pop()

	if p.isAnyOf(token.KindIdentifier, token.KindTemp) && p.isPos(1, token.KindDot) {
		p.termKind(treeKindSchemaName)
		p.termReq(token.KindDot)
	}
	p.termKindReq(treeKindTableName, token.KindIdentifier)

	if p.term(token.KindAs) {
		p.termKindReq(treeKindTableAlias, token.KindIdentifier)
	}

	if p.term(token.KindIndexed) {
		p.termReq(token.KindBy)
		p.termKindReq(treeKindIndexName, token.KindIdentifier)
	} else if p.term(token.KindNot) {
		p.termReq(token.KindIndexed)
	}
}

// returningClause parses a returning clause.
func (p *Parser) returningClause() {
	if !p.is(token.KindReturning) {
		return
	}

	p.pushChild(treeKindReturningClause)
	defer p.pop()

	p.termReq(token.KindReturning)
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
		if p.term(token.KindAs) {
			p.termKindReq(treeKindColumnAlias, token.KindIdentifier)
		} else {
			p.termKind(treeKindColumnAlias, token.KindIdentifier)
		}
	} else if p.is(token.KindAsterisk) {
		p.term()
	} else {
		p.errorUnexpected()
	}
}

// whereClause parses a where clause.
func (p *Parser) whereClause() {
	if !p.is(token.KindWhere) {
		return
	}

	p.pushChild(treeKindWhereClause)
	defer p.pop()

	p.termReq(token.KindWhere)
	p.expression()
}

// detach parses a detach statement.
func (p *Parser) detach() {
	p.pushChild(treeKindDetach)
	defer p.pop()

	p.termReq(token.KindDetach)
	p.term(token.KindDatabase)
	p.termKindReq(treeKindSchemaName, token.KindIdentifier, token.KindTemp)
}

func (p *Parser) drop() {
	switch p.tokenPos(1, token.KindIndex, token.KindTable, token.KindTrigger, token.KindView) {
	case token.KindIndex:
		p.dropIndex()
	case token.KindTable:
		p.dropTable()
	case token.KindTrigger:
		p.dropTrigger()
	default: // token.KindView
		p.dropView()
	}
}

// dropIndex parses a drop index statement.
func (p *Parser) dropIndex() {
	p.pushChild(treeKindDropIndex)
	defer p.pop()

	p.termReq(token.KindDrop)
	p.termReq(token.KindIndex)

	if p.term(token.KindIf) {
		p.termReq(token.KindExists)
	}

	if p.isAnyOf(token.KindIdentifier, token.KindTemp) && p.isPos(1, token.KindDot) {
		p.termKind(treeKindSchemaName)
		p.termReq(token.KindDot)
	}
	p.termKindReq(treeKindIndexName, token.KindIdentifier)
}

// dropTable parses a drop table statement.
func (p *Parser) dropTable() {
	p.pushChild(treeKindDropTable)
	defer p.pop()

	p.termReq(token.KindDrop)
	p.termReq(token.KindTable)

	if p.term(token.KindIf) {
		p.termReq(token.KindExists)
	}

	if p.isAnyOf(token.KindIdentifier, token.KindTemp) && p.isPos(1, token.KindDot) {
		p.termKind(treeKindSchemaName)
		p.termReq(token.KindDot)
	}
	p.termKindReq(treeKindTableName, token.KindIdentifier)
}

// dropTrigger parses a drop trigger statement.
func (p *Parser) dropTrigger() {
	p.pushChild(treeKindDropTrigger)
	defer p.pop()

	p.termReq(token.KindDrop)
	p.termReq(token.KindTrigger)

	if p.term(token.KindIf) {
		p.termReq(token.KindExists)
	}

	if p.isAnyOf(token.KindIdentifier, token.KindTemp) && p.isPos(1, token.KindDot) {
		p.termKind(treeKindSchemaName)
		p.termReq(token.KindDot)
	}
	p.termKindReq(treeKindTriggerName, token.KindIdentifier)
}

// dropView parses a drop view statement.
func (p *Parser) dropView() {
	p.pushChild(treeKindDropView)
	defer p.pop()

	p.termReq(token.KindDrop)
	p.termReq(token.KindView)

	if p.term(token.KindIf) {
		p.termReq(token.KindExists)
	}

	if p.isAnyOf(token.KindIdentifier, token.KindTemp) && p.isPos(1, token.KindDot) {
		p.termKind(treeKindSchemaName)
		p.termReq(token.KindDot)
	}
	p.termKindReq(treeKindViewName, token.KindIdentifier)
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

	for p.is(token.KindOr) {
		exp := p.pop()
		p.pushKind(treeKindOr)
		p.addChild(exp)

		p.termReq(token.KindOr)

		p.addChild(p.expression2())
	}

	return p.pop()
}

// expression2 parses a expression with precedence at least 2.
func (p *Parser) expression2() *tree {
	p.push(p.expression3())

	for p.is(token.KindAnd) {
		exp := p.pop()
		p.pushKind(treeKindAnd)
		p.addChild(exp)

		p.termReq(token.KindAnd)

		p.addChild(p.expression3())
	}

	return p.pop()
}

// expression3 parses a expression with precedence at least 3.
func (p *Parser) expression3() *tree {
	if p.is(token.KindNot) && !p.isPos(1, token.KindExists) {
		return p.expression3WithNot()
	}

	return p.expression4()
}

func (p *Parser) isStartOfExpression3WithNot() bool {
	return p.is(token.KindNot) && !p.isPos(1, token.KindExists)
}

func (p *Parser) expression3WithNot() *tree {
	p.pushKind(treeKindNot)
	p.termReq(token.KindNot)
	p.addChild(p.expression3())
	return p.pop()
}

func (p *Parser) expression4List() *tree {
	p.pushKind(treeKindCommaList)

	p.addChild(p.expression4())
	for p.term(token.KindComma) {
		p.addChild(p.expression4())
	}

	return p.pop()
}

// expression4 parses a expression with precedence at least 4.
func (p *Parser) expression4() *tree {
	p.push(p.expression5())

	for {
		if p.isAnyOf(token.KindEqual, token.KindEqualEqual) {
			p.equal()
		} else if p.isAnyOf(token.KindLessThanGreaterThan, token.KindExclamationEqual) {
			p.notEqual()
		} else if p.is(token.KindIs) {
			p.parseIsExpressions()
		} else if p.is(token.KindBetween) {
			p.between()
		} else if p.is(token.KindIn) {
			p.in()
		} else if p.is(token.KindGlob) {
			p.glob()
		} else if p.is(token.KindRegexp) {
			p.regexp()
		} else if p.is(token.KindMatch) {
			p.match()
		} else if p.is(token.KindLike) {
			p.like()
		} else if p.is(token.KindIsnull) {
			p.parseIsnull()
		} else if p.is(token.KindNotnull) {
			p.notnull()
		} else if p.is(token.KindNot) {
			p.expression4Not()
		} else {
			break
		}
	}

	return p.pop()
}

func (p *Parser) expression4Not() {
	if p.isPos(1, token.KindBetween) {
		p.notBetween()
	} else if p.isPos(1, token.KindIn) {
		p.notIn()
	} else if p.isPos(1, token.KindGlob) {
		p.notGlob()
	} else if p.isPos(1, token.KindRegexp) {
		p.notRegexp()
	} else if p.isPos(1, token.KindMatch) {
		p.notMatch()
	} else if p.isPos(1, token.KindLike) {
		p.notLike()
	} else if p.isPos(1, token.KindNull) {
		p.notNull()
	}
}

func (p *Parser) equal() {
	t := p.pop()
	p.pushKind(treeKindEqual)
	p.addChild(t)
	p.termReq(token.KindEqual, token.KindEqualEqual)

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
	p.termReq(token.KindLessThanGreaterThan, token.KindExclamationEqual)

	if p.isStartOfExpression3WithNot() {
		p.addChild(p.expression3WithNot())
	} else {
		p.addChild(p.expression5())
	}
}

// parseIsExpressions parses a is, is not, is distinct, and is not distinct expression.
func (p *Parser) parseIsExpressions() {
	if p.isSeq(token.KindIs, token.KindNot, token.KindDistinct) {
		p.parseIsNotDistinct()
	} else if p.isSeq(token.KindIs, token.KindNot) {
		p.parseIsNot()
	} else if p.isSeq(token.KindIs, token.KindDistinct) {
		p.parseIsDistinct()
	} else {
		p.parseIs()
	}
}

func (p *Parser) parseIsNot() {
	t := p.pop()
	p.pushKind(treeKindIsNot)
	p.addChild(t)

	p.termReq(token.KindIs)
	p.termReq(token.KindNot)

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

	p.termReq(token.KindIs)
	p.termReq(token.KindNot)
	p.termReq(token.KindDistinct)
	p.termReq(token.KindFrom)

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

	p.termReq(token.KindIs)
	p.termReq(token.KindDistinct)
	p.termReq(token.KindFrom)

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

	p.termReq(token.KindIs)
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
	p.termReq(token.KindBetween)
	p.addChild(p.expression3())
	p.termReq(token.KindAnd)
	p.addChild(p.expression3())
}

// notBetween parses a not between expression.
func (p *Parser) notBetween() {
	t := p.pop()
	p.pushKind(treeKindNotBetween)
	p.addChild(t)

	p.termReq(token.KindNot)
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
	p.term(token.KindIn)

	if p.term(token.KindLeftParen) {
		if p.isAnyOf(token.KindWith, token.KindSelect) {
			p.selectStatement(p.withClause())
		} else if p.isStartOfExpression() {
			p.expressionList()
		}

		p.termReq(token.KindRightParen)
		return
	}

	if p.isAnyOf(token.KindIdentifier, token.KindTemp) && p.isPos(1, token.KindDot) {
		p.termKind(treeKindSchemaName)
		p.termReq(token.KindDot)
	}

	if p.isSeq(token.KindIdentifier, token.KindLeftParen) {
		p.termKind(treeKindTableFunctionName, token.KindIdentifier)
		p.termReq(token.KindLeftParen)
		if p.isStartOfExpressionAtLeast4() {
			p.addChild(p.expression4List())
		}
		p.termReq(token.KindRightParen)
	} else {
		p.termKindReq(treeKindTableName, token.KindIdentifier)
	}
}

// notIn parses a not in expression.
func (p *Parser) notIn() {
	t := p.pop()
	p.pushKind(treeKindNotIn)
	p.addChild(t)

	p.termReq(token.KindNot)
	p.addIn()
}

func (p *Parser) glob() {
	t := p.pop()
	p.pushKind(treeKindGlob)
	p.addChild(t)

	p.termReq(token.KindGlob)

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

	p.termReq(token.KindNot)
	p.termReq(token.KindGlob)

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

	p.termReq(token.KindRegexp)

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

	p.termReq(token.KindNot)
	p.termReq(token.KindRegexp)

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

	p.termReq(token.KindMatch)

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

	p.termReq(token.KindNot)
	p.termReq(token.KindMatch)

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

	p.termReq(token.KindNot)
	p.addLike()
}

func (p *Parser) addLike() {
	p.termReq(token.KindLike)

	if p.isStartOfExpression3WithNot() {
		p.addChild(p.expression3WithNot())
	} else {
		p.addChild(p.expression5())
	}

	// apparently there is an error in the ESCAPE precedence documentation
	if p.term(token.KindEscape) {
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

	p.termReq(token.KindIsnull)
}

func (p *Parser) notnull() {
	t := p.pop()
	p.pushKind(treeKindNotnull)
	p.addChild(t)

	p.termReq(token.KindNotnull)
}

func (p *Parser) notNull() {
	t := p.pop()
	p.pushKind(treeKindNotNull)
	p.addChild(t)

	p.termReq(token.KindNot)
	p.termReq(token.KindNull)
}

// isStartOfExpressionAtLeast4 reports whether p.tok[0] is a start of expression of precedence at least 4.
func (p *Parser) isStartOfExpressionAtLeast4() bool {
	return p.isStartOfExpression() && !p.is(token.KindNot)
}

// expression5 parses a expression with precedence at least 5.
func (p *Parser) expression5() *tree {
	p.push(p.expression6())

	for {
		t := p.pop()
		if p.is(token.KindLessThan) {
			p.pushKind(treeKindLessThan)
		} else if p.is(token.KindLessThanOrEqual) {
			p.pushKind(treeKindLessThanOrEqual)
		} else if p.is(token.KindGreaterThan) {
			p.pushKind(treeKindGreaterThan)
		} else if p.is(token.KindGreaterThanOrEqual) {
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
		if p.is(token.KindAmpersand) {
			p.pushKind(treeKindBitAnd)
		} else if p.is(token.KindPipe) {
			p.pushKind(treeKindBitOr)
		} else if p.is(token.KindLessThanLessThan) {
			p.pushKind(treeKindLeftShift)
		} else if p.is(token.KindGreaterThanGreaterThan) {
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
		if p.is(token.KindPlus) {
			p.pushKind(treeKindAdd)
		} else if p.is(token.KindMinus) {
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
		if p.is(token.KindAsterisk) {
			p.pushKind(treeKindMultiply)
		} else if p.is(token.KindSlash) {
			p.pushKind(treeKindDivide)
		} else if p.is(token.KindPercent) {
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
		if p.is(token.KindPipePipe) {
			p.pushKind(treeKindConcatenate)
		} else if p.is(token.KindMinusGreaterThan) {
			p.pushKind(treeKindExtract1)
		} else if p.is(token.KindMinusGreaterThanGreaterThan) {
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

	if !p.is(token.KindCollate) {
		return p.pop()
	}

	t := p.pop()
	p.pushKind(treeKindCollate)
	p.addChild(t)

	p.termReq(token.KindCollate)
	p.termKindReq(treeKindCollationName, token.KindIdentifier)
	return p.pop()
}

// expression11 parses a expression with precedence at least 11.
func (p *Parser) expression11() *tree {
	var k treeKind
	if p.is(token.KindTilde) {
		k = treeKindBitNot
	} else if p.is(token.KindPlus) {
		k = treeKindPrefixPlus
	} else if p.is(token.KindMinus) {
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
	} else if p.isSeq(token.KindIdentifier, token.KindLeftParen) {
		return p.functionCall()
	} else if p.isAnyOf(token.KindIdentifier, token.KindTemp) {
		return p.columnReference()
	} else if p.is(token.KindLeftParen) {
		if p.isAnyOfPos(1, token.KindSelect, token.KindWith) {
			return p.parenSelect()
		}
		return p.parenExpression()
	} else if p.is(token.KindCast) {
		return p.castExpression()
	} else if p.is(token.KindNot) {
		// can only be NOT EXISTS, see expression3
		return p.notExists()
	} else if p.is(token.KindExists) {
		return p.exists()
	} else if p.is(token.KindCase) {
		return p.caseExpression()
	} else if p.is(token.KindRaise) {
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

	return p.isAnyOf(token.KindIdentifier, token.KindTemp, token.KindTilde, token.KindPlus,
		token.KindMinus, token.KindNot, token.KindLeftParen, token.KindCast, token.KindExists,
		token.KindCase, token.KindRaise)
}

// isLiteralValue reports whether p.tok[0] is a literal value.
func (p *Parser) isLiteralValue() bool {
	if p.isAnyOf(token.KindNumeric, token.KindString, token.KindBlob,
		token.KindNull, token.KindCurrentTime, token.KindCurrentDate,
		token.KindCurrentTimestamp, token.KindRowId,
	) {
		return true
	}

	if !p.is(token.KindIdentifier) {
		return false
	}

	lex := strings.ToLower(string(p.tok[0].Lexeme))
	return lex == "true" || lex == "false"
}

// isBindParameter reports whether p.tok[0] is a bind parameter.
func (p *Parser) isBindParameter() bool {
	return p.isAnyOf(token.KindAtVariable, token.KindColonVariable, token.KindDollarVariable, token.KindQuestionVariable)
}

// columnReference parses a column reference.
func (p *Parser) columnReference() *tree {
	p.pushKind(treeKindColumnReference)

	if p.isAnyOfPos(0, token.KindIdentifier, token.KindTemp) && p.isPos(1, token.KindDot) &&
		p.isAnyOfPos(2, token.KindIdentifier, token.KindTemp) && p.isPos(3, token.KindDot) {
		p.termKind(treeKindSchemaName, token.KindIdentifier, token.KindTemp)
		p.termReq(token.KindDot)
		p.termKind(treeKindTableName, token.KindIdentifier, token.KindTemp)
		p.termReq(token.KindDot)
		p.termKindReq(treeKindColumnName, token.KindIdentifier, token.KindTemp)
	} else if p.isAnyOfPos(0, token.KindIdentifier, token.KindTemp) && p.isPos(1, token.KindDot) {
		p.termKind(treeKindTableName, token.KindIdentifier, token.KindTemp)
		p.termReq(token.KindDot)
		p.termKindReq(treeKindColumnName, token.KindIdentifier, token.KindTemp)
	} else {
		p.termKindReq(treeKindColumnName, token.KindIdentifier, token.KindTemp)
	}

	return p.pop()
}

// functionCall parses a function call.
func (p *Parser) functionCall() *tree {
	p.pushKind(treeKindFunctionCall)

	p.termKindReq(treeKindFunctionName, token.KindIdentifier)
	p.termReq(token.KindLeftParen)
	p.functionArguments()
	p.termReq(token.KindRightParen)
	p.filterClause()
	p.overClause()

	return p.pop()
}

// functionCall parses the arguments of a function call.
func (p *Parser) functionArguments() {
	p.pushChild(treeKindFunctionArguments)
	defer p.pop()

	if !p.is(token.KindDistinct) && !p.isStartOfExpression() && !p.is(token.KindAsterisk) {
		return
	}

	if p.term(token.KindAsterisk) {
		return
	}

	p.term(token.KindDistinct)
	p.expressionList()
	p.orderByClause()
}

// orderByClause parses an order by clause.
func (p *Parser) orderByClause() {
	if !p.is(token.KindOrder) {
		return
	}

	p.pushChild(treeKindOrderByClause)
	defer p.pop()

	p.termReq(token.KindOrder)
	p.termReq(token.KindBy)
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

	p.term(token.KindAsc, token.KindDesc)

	if p.term(token.KindNulls) {
		p.termReq(token.KindFirst, token.KindLast)
	}
}

// filterClause parses a filter clause.
func (p *Parser) filterClause() {
	if !p.is(token.KindFilter) {
		return
	}

	p.pushChild(treeKindFilterClause)
	defer p.pop()

	p.termReq(token.KindFilter)
	p.termReq(token.KindLeftParen)
	p.termReq(token.KindWhere)
	p.expression()
	p.termReq(token.KindRightParen)
}

// overClause parses a over clause.
func (p *Parser) overClause() {
	if !p.is(token.KindOver) {
		return
	}

	p.pushChild(treeKindOverClause)
	defer p.pop()

	p.termReq(token.KindOver)

	if p.is(token.KindIdentifier) {
		p.termKind(treeKindWindowName, token.KindIdentifier)
	} else {
		p.windowDefinition()
	}
}

// windowDefinition parses a window definition.
func (p *Parser) windowDefinition() {
	p.pushChild(treeKindWindowDefinition)
	defer p.pop()

	p.termReq(token.KindLeftParen)

	p.termKind(treeKindWindowName, token.KindIdentifier)
	p.partitionBy()
	p.orderByClause()
	p.frameSpec()

	p.termReq(token.KindRightParen)
}

func (p *Parser) partitionBy() {
	if !p.is(token.KindPartition) {
		return
	}

	p.pushChild(treeKindPartitionBy)
	defer p.pop()

	p.termReq(token.KindPartition)
	p.termReq(token.KindBy)
	p.expressionList()
}

// frameSpec parses a frame spec clause.
func (p *Parser) frameSpec() {
	if !p.isAnyOf(token.KindRange, token.KindRows, token.KindGroups) {
		return
	}

	p.pushChild(treeKindFrameSpec)
	defer p.pop()

	p.termReq(token.KindRange, token.KindRows, token.KindGroups)

	if p.is(token.KindBetween) {
		p.frameSpecBetween()
	} else if p.is(token.KindUnbounded) {
		p.term()
		p.termReq(token.KindPreceding)
	} else if p.is(token.KindCurrent) {
		p.term()
		p.termReq(token.KindRow)
	} else if p.isStartOfExpression() {
		p.expression()
		p.termReq(token.KindPreceding)
	} else {
		p.errorUnexpected()
	}

	if p.term(token.KindExclude) {
		switch p.token(token.KindNo, token.KindCurrent, token.KindGroup, token.KindTies) {
		case token.KindNo:
			p.termReq()
			p.termReq(token.KindOthers)
		case token.KindCurrent:
			p.termReq()
			p.termReq(token.KindRow)
		case token.KindGroup:
			p.termReq()
		default: //token.KindTies
			p.termReq()
		}
	}
}

// frameSpecBetween parses the between part of a frame spec.
func (p *Parser) frameSpecBetween() {
	p.pushChild(treeKindFrameSpecBetween)
	defer p.pop()

	p.termReq(token.KindBetween)

	if p.is(token.KindUnbounded) {
		p.term()
		p.termReq(token.KindPreceding)
	} else if p.is(token.KindCurrent) {
		p.term()
		p.termReq(token.KindRow)
	} else if p.isStartOfExpressionAtLeast4() {
		p.pushKind(treeKindExpression)
		p.addChild(p.expression4())
		p.addChild(p.pop())

		p.termReq(token.KindPreceding, token.KindFollowing)
	} else {
		p.errorUnexpected()
	}

	p.termReq(token.KindAnd)

	if p.is(token.KindUnbounded) {
		p.term()
		p.termReq(token.KindFollowing)
	} else if p.is(token.KindCurrent) {
		p.term()
		p.termReq(token.KindRow)
	} else if p.isStartOfExpressionAtLeast4() {
		p.pushKind(treeKindExpression)
		p.addChild(p.expression4())
		p.addChild(p.pop())

		p.termReq(token.KindPreceding, token.KindFollowing)
	} else {
		p.errorUnexpected()
	}
}

func (p *Parser) parenSelect() *tree {
	p.pushKind(treeKindParenSelect)

	p.termReq(token.KindLeftParen)
	p.selectStatement(p.withClause())
	p.termReq(token.KindRightParen)

	return p.pop()
}

// parenExpression parses a expression enclosed in parenthesis.
func (p *Parser) parenExpression() *tree {
	p.pushKind(treeKindParenExpression)

	p.termReq(token.KindLeftParen)
	p.expressionList()
	p.termReq(token.KindRightParen)

	return p.pop()
}

// castExpression parses a cast expression.
func (p *Parser) castExpression() *tree {
	p.pushKind(treeKindCast)

	p.termReq(token.KindCast)
	p.termReq(token.KindLeftParen)
	p.expression()
	p.termReq(token.KindAs)
	p.typeName()
	p.termReq(token.KindRightParen)

	return p.pop()
}

// exists parses a exists expression.
func (p *Parser) exists() *tree {
	p.pushKind(treeKindExists)

	p.termReq(token.KindExists)
	p.termReq(token.KindLeftParen)
	p.selectStatement(p.withClause())
	p.termReq(token.KindRightParen)

	return p.pop()
}

func (p *Parser) notExists() *tree {
	p.pushKind(treeKindNot)

	p.termReq(token.KindNot)
	p.addChild(p.exists())

	return p.pop()
}

// caseExpression parses a case expression.
func (p *Parser) caseExpression() *tree {
	p.pushKind(treeKindCase)

	p.termReq(token.KindCase)
	if p.isStartOfExpression() {
		p.expression()
	}

	p.when()
	for p.is(token.KindWhen) {
		p.when()
	}
	p.caseElse()

	p.termReq(token.KindEnd)

	return p.pop()
}

// when parses a when part of a case expression.
func (p *Parser) when() {
	p.pushChild(treeKindWhen)
	defer p.pop()

	p.termReq(token.KindWhen)
	p.expression()
	p.termReq(token.KindThen)
	p.expression()
}

// caseElse parses an else part of a case expression.
func (p *Parser) caseElse() {
	if !p.is(token.KindElse) {
		return
	}

	p.pushChild(treeKindElse)
	defer p.pop()

	p.termReq(token.KindElse)
	p.expression()
}

// raise parses a raise function call.
func (p *Parser) raise() *tree {
	p.pushKind(treeKindRaise)

	p.termReq(token.KindRaise)
	p.termReq(token.KindLeftParen)

	switch p.token(token.KindIgnore, token.KindRollback, token.KindAbort, token.KindFail) {
	case token.KindIgnore:
		p.termReq()
	default:
		p.termReq()
		p.termReq(token.KindComma)
		p.errorMessage()
	}

	p.termReq(token.KindRightParen)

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

	switch p.token(token.KindInsert, token.KindReplace) {
	case token.KindInsert:
		p.termReq()

		if p.term(token.KindOr) {
			p.termReq(token.KindAbort, token.KindFail, token.KindIgnore, token.KindReplace, token.KindRollback)
		}
	default:
		p.termReq(token.KindReplace)
	}

	p.termReq(token.KindInto)

	if p.isAnyOfPos(0, token.KindIdentifier, token.KindTemp) && p.isPos(1, token.KindDot) {
		p.termKind(treeKindSchemaName, token.KindIdentifier, token.KindTemp)
		p.termReq(token.KindDot)
	}

	p.termKindReq(treeKindTableName, token.KindIdentifier, token.KindTemp)

	if p.term(token.KindAs) {
		p.termKindReq(treeKindTableAlias, token.KindIdentifier)
	}

	if p.term(token.KindLeftParen) {
		p.columnNameList()
		p.termReq(token.KindRightParen)
	}

	switch p.token(token.KindValues, token.KindWith, token.KindSelect, token.KindDefault) {
	case token.KindValues:
		p.termReq()
		p.addChild(p.insertValuesList())
		p.upsertClause()
	case token.KindWith, token.KindSelect:
		p.selectStatement(p.withClause())
		p.upsertClause()
	default:
		p.termReq(token.KindDefault)
		p.termReq(token.KindValues)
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

	p.termReq(token.KindLeftParen)
	p.expressionList()
	p.termReq(token.KindRightParen)
}

// upsertClause parses a upsert clause.
func (p *Parser) upsertClause() {
	if !p.is(token.KindOn) {
		return
	}

	p.pushChild(treeKindUpsertClause)
	defer p.pop()

	p.upsertClauseItem()
	for p.is(token.KindOn) {
		p.upsertClauseItem()
	}
}

// upsertClauseItem parses a item of an upsert clause.
func (p *Parser) upsertClauseItem() {
	p.pushChild(treeKindUpsertClauseItem)
	defer p.pop()

	p.termReq(token.KindOn)
	p.termReq(token.KindConflict)

	if p.term(token.KindLeftParen) {
		p.indexedColumnExprList()
		p.termReq(token.KindRightParen)
		p.whereClause()
	}

	p.termReq(token.KindDo)

	switch p.token(token.KindNothing, token.KindUpdate) {
	case token.KindNothing:
		p.termReq()
	default:
		p.termReq(token.KindUpdate)
		p.termReq(token.KindSet)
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

	switch p.token(token.KindIdentifier, token.KindLeftParen) {
	case token.KindIdentifier:
		p.termKind(treeKindColumnName)
	default: //token.KindLeftParen
		p.termReq()
		p.columnNameList()
		p.termReq(token.KindRightParen)
	}

	p.termReq(token.KindEqual)
	p.expression()
}

func (p *Parser) with() {
	withClause := p.withClause()
	switch p.token(token.KindDelete, token.KindInsert, token.KindReplace, token.KindSelect, token.KindUpdate) {
	case token.KindDelete:
		p.delete(withClause)
	case token.KindInsert, token.KindReplace:
		p.insert(withClause)
	case token.KindSelect:
		p.selectStatement(withClause)
	default: // token.KindUpdate:
		p.update(withClause)
	}
}

// pragma parses a pragma statement.
func (p *Parser) pragma() {
	p.pushChild(treeKindPragma)
	defer p.pop()

	p.termReq(token.KindPragma)

	if p.isAnyOfPos(0, token.KindIdentifier, token.KindTemp) && p.isPos(1, token.KindDot) {
		p.termKind(treeKindSchemaName, token.KindIdentifier, token.KindTemp)
		p.termReq(token.KindDot)
	}
	p.termKindReq(treeKindPragmaName, token.KindIdentifier, token.KindTemp)

	if p.term(token.KindEqual) {
		p.pragmaValue()
	} else if p.term(token.KindLeftParen) {
		p.pragmaValue()
		p.termReq(token.KindRightParen)
	}
}

// pragmaValue parses a pragma value.
func (p *Parser) pragmaValue() {
	p.pushChild(treeKindPragmaValue)
	defer p.pop()

	p.term(token.KindPlus, token.KindMinus)

	if p.isAnyOf(token.KindNumeric, token.KindIdentifier, token.KindString) || p.isKeyword() {
		p.term()
	} else {
		p.errorUnexpected()
	}
}

// reindex parses a reindex statement.
func (p *Parser) reindex() {
	p.pushChild(treeKindReindex)
	defer p.pop()

	p.termReq(token.KindReindex)

	if p.isAnyOf(token.KindIdentifier, token.KindTemp) && p.isPos(1, token.KindDot) {
		p.termKind(treeKindSchemaName)
		p.term(token.KindDot)
		p.termKindReq(treeKindTableOrIndexName, token.KindIdentifier)
	} else {
		p.termKind(treeKindCollationTableOrIndexName, token.KindIdentifier)
	}
}

// release parses a release statement.
func (p *Parser) release() {
	p.pushChild(treeKindRelease)
	defer p.pop()

	p.termReq(token.KindRelease)
	p.term(token.KindSavepoint)
	p.termKindReq(treeKindSavepointName, token.KindIdentifier)
}

// savepoint parses a savepoint statement.
func (p *Parser) savepoint() {
	p.pushChild(treeKindSavepoint)
	defer p.pop()

	p.termReq(token.KindSavepoint)
	p.termKindReq(treeKindSavepointName, token.KindIdentifier)
}

// selectStatement parses a select statement.
func (p *Parser) selectStatement(withClause *tree) {
	p.pushChild(treeKindSimpleSelect)
	defer p.pop()

	if withClause != nil {
		p.addChild(withClause)
	}

	p.selectCore()

	if p.isAnyOf(token.KindUnion, token.KindIntersect, token.KindExcept) {
		p.changeTreeKind(treeKindCompoundSelect)
		for p.isAnyOf(token.KindUnion, token.KindIntersect, token.KindExcept) {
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

	if p.is(token.KindValues) {
		p.valuesClause()
		return
	}

	p.termReq(token.KindSelect)

	p.term(token.KindAll, token.KindDistinct)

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

	if p.is(token.KindAsterisk) {
		p.term()
	} else if p.isAnyOf(token.KindIdentifier, token.KindTemp) && p.isPos(1, token.KindDot) && p.isPos(2, token.KindAsterisk) {
		p.termKind(treeKindTableName)
		p.termReq(token.KindDot)
		p.termReq(token.KindAsterisk)
	} else { // p.isStartOfExpression()
		p.expression()
		if p.term(token.KindAs) {
			p.termKindReq(treeKindColumnAlias, token.KindIdentifier)
		} else {
			p.termKind(treeKindColumnAlias, token.KindIdentifier)
		}
	}
}

// fromClause parses a from clause.
func (p *Parser) fromClause() {
	if !p.is(token.KindFrom) {
		return
	}

	p.pushChild(treeKindFromClause)
	defer p.pop()

	p.termReq(token.KindFrom)
	p.joinClause()
}

// joinClause parses a join clause.
func (p *Parser) joinClause() {
	p.pushChild(treeKindJoinClause)
	defer p.pop()

	p.tableOrSubquery()

	for p.isAnyOf(token.KindComma, token.KindCross, token.KindFull, token.KindInner, token.KindLeft,
		token.KindNatural, token.KindOuter, token.KindRight, token.KindJoin) {
		p.joinOperator()
		p.tableOrSubquery()
		p.joinConstraint()
	}
}

// joinOperator parses a join operator.
func (p *Parser) joinOperator() {
	p.pushChild(treeKindJoinOperator)
	defer p.pop()

	if p.term(token.KindComma) {
		return
	}

	for range 3 {
		if !p.term(token.KindCross, token.KindFull, token.KindInner, token.KindLeft, token.KindNatural,
			token.KindOuter, token.KindRight) {
			break
		}
	}

	p.termReq(token.KindJoin)
}

// joinConstraint parses a join constraint.
func (p *Parser) joinConstraint() {
	if !p.isAnyOf(token.KindOn, token.KindUsing) {
		return
	}

	p.pushChild(treeKindJoinConstraint)
	defer p.pop()

	if p.term(token.KindOn) {
		p.expression()
	} else if p.term(token.KindUsing) {
		p.termReq(token.KindLeftParen)
		p.columnNameList()
		p.termReq(token.KindRightParen)
	}
}

// tableOrSubquery parses a table-or-subquery clause.
func (p *Parser) tableOrSubquery() {
	p.pushChild(treeKindTableOrSubquery)
	defer p.pop()

	if p.isAnyOf(token.KindIdentifier, token.KindTemp) {
		p.tableOrSubquery_table()
		return
	}

	p.termReq(token.KindLeftParen)

	switch p.token(token.KindWith, token.KindSelect, token.KindIdentifier, token.KindTemp, token.KindLeftParen) {
	case token.KindWith, token.KindSelect:
		p.selectStatement(p.withClause())

		p.termReq(token.KindRightParen)

		if p.term(token.KindAs) {
			p.termKindReq(treeKindTableAlias, token.KindIdentifier)
		} else {
			p.termKind(treeKindTableAlias, token.KindIdentifier)
		}
	case token.KindIdentifier, token.KindTemp, token.KindLeftParen:
		p.joinClause()
		p.termReq(token.KindRightParen)
	}
}

// tableOrSubquery_table parses a table-or-subquery that is a table.
func (p *Parser) tableOrSubquery_table() {
	if p.isAnyOf(token.KindIdentifier, token.KindTemp) && p.isPos(1, token.KindDot) {
		p.termKind(treeKindSchemaName)
		p.termReq(token.KindDot)
	}

	if p.isPos(1, token.KindLeftParen) {
		p.termKindReq(treeKindTableFunctionName, token.KindIdentifier, token.KindTemp)

		p.termReq(token.KindLeftParen)
		p.expressionList()
		p.termReq(token.KindRightParen)

		if p.term(token.KindAs) {
			p.termKindReq(treeKindTableAlias, token.KindIdentifier)
		} else {
			p.termKind(treeKindTableAlias, token.KindIdentifier)
		}
		return
	}

	p.termKindReq(treeKindTableName, token.KindIdentifier, token.KindTemp)

	if p.term(token.KindAs) {
		p.termKindReq(treeKindTableAlias, token.KindIdentifier)
	} else {
		p.termKind(treeKindTableAlias, token.KindIdentifier)
	}

	if p.term(token.KindIndexed) {
		p.termReq(token.KindBy)
		p.termKindReq(treeKindIndexName, token.KindIdentifier)
	} else if p.term(token.KindNot) {
		p.termReq(token.KindIndexed)
	}
}

// groupByClause parses a group by clause.
func (p *Parser) groupByClause() {
	if !p.is(token.KindGroup) {
		return
	}

	p.pushChild(treeKindGroupByClause)
	defer p.pop()

	p.termReq(token.KindGroup)
	p.termReq(token.KindBy)
	p.expressionList()
}

// havingClause parses a having clause.
func (p *Parser) havingClause() {
	if !p.is(token.KindHaving) {
		return
	}

	p.pushChild(treeKindHavingClause)
	defer p.pop()

	p.termReq(token.KindHaving)
	p.expression()
}

// windowClause parses a window clause.
func (p *Parser) windowClause() {
	if !p.is(token.KindWindow) {
		return
	}

	p.pushChild(treeKindWindowClause)
	defer p.pop()

	p.termReq(token.KindWindow)
	p.windowClauseItemList()
}

func (p *Parser) windowClauseItemList() {
	p.list(p.windowClauseItem)
}

// windowClauseItem parses a window declaration.
func (p *Parser) windowClauseItem() {
	p.pushChild(treeKindWindowClauseItem)
	defer p.pop()

	p.termKindReq(treeKindWindowName, token.KindIdentifier)
	p.termReq(token.KindAs)
	p.windowDefinition()
}

// valuesClause parses a values clause.
func (p *Parser) valuesClause() {
	p.pushChild(treeKindValuesClause)
	defer p.pop()

	p.termReq(token.KindValues)
	p.valuesItemList()
}

func (p *Parser) valuesItemList() {
	p.list(p.valuesItem)
}

// valuesItem parses a item of a values clause.
func (p *Parser) valuesItem() {
	p.pushChild(treeKindValuesItem)
	defer p.pop()

	p.termReq(token.KindLeftParen)
	p.expressionList()
	p.termReq(token.KindRightParen)
}

// compoundOperator parses a item of a compound operator.
func (p *Parser) compoundOperator() {
	p.pushChild(treeKindCompoundOperator)
	defer p.pop()

	switch p.token(token.KindUnion, token.KindIntersect, token.KindExcept) {
	case token.KindUnion:
		p.termReq()
		p.term(token.KindAll)
	default: // token.KindIntersect, token.KindExcept
		p.termReq()
	}
}

// limitClause parses a limit clause.
func (p *Parser) limitClause() {
	if !p.is(token.KindLimit) {
		return
	}

	p.pushChild(treeKindLimitClause)
	defer p.pop()

	p.termReq(token.KindLimit)
	p.expression()

	if p.term(token.KindOffset, token.KindComma) {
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

	p.termReq(token.KindUpdate)

	if p.term(token.KindOr) {
		p.termReq(token.KindAbort, token.KindFail, token.KindIgnore, token.KindReplace, token.KindRollback)
	}

	p.qualifiedTableName()

	p.termReq(token.KindSet)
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

	p.termReq(token.KindVacuum)
	p.termKind(treeKindSchemaName, token.KindIdentifier, token.KindTemp)

	if p.term(token.KindInto) {
		p.pushKind(treeKindFileName)
		p.expression()
		p.addChild(p.pop())
	}
}

func (p *Parser) list(item func()) {
	p.pushChild(treeKindCommaList)
	defer p.pop()

	item()
	for p.term(token.KindComma) {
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

func (p *Parser) is(k token.Kind) bool {
	return p.isPos(0, k)
}

func (p *Parser) isPos(pos int, k token.Kind) bool {
	return p.tok[pos].Kind == k
}

func (p *Parser) isSeq(k0, k1 token.Kind, ks ...token.Kind) bool {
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

func (p *Parser) isAnyOf(k0, k1 token.Kind, ks ...token.Kind) bool {
	return p.isAnyOfPos(0, k0, k1, ks...)
}

func (p *Parser) isAnyOfPos(pos int, k0, k1 token.Kind, ks ...token.Kind) bool {
	if p.tok[pos].Kind == k0 || p.tok[pos].Kind == k1 {
		return true
	}
	return slices.Contains(ks, p.tok[pos].Kind)
}

func (p *Parser) isKeyword() bool {
	return p.tok[0].Kind.IsKeyword()
}

func (p *Parser) term(tokKinds ...token.Kind) bool {
	return p.termKind(treeKindToken, tokKinds...)
}

func (p *Parser) termKind(treeKind treeKind, tokKinds ...token.Kind) bool {
	if len(tokKinds) > 0 && !slices.Contains(tokKinds, p.tok[0].Kind) {
		return false
	}
	t := newTerminal(treeKind, p.tok[0])
	p.addChild(t)
	p.advance()
	return true
}

func (p *Parser) termReq(tokKinds ...token.Kind) {
	p.termKindReq(treeKindToken, tokKinds...)
}

func (p *Parser) termKindReq(treeKind treeKind, tokKinds ...token.Kind) {
	if len(tokKinds) > 0 {
		p.token(tokKinds[0], tokKinds[1:]...)
	}
	t := newTerminal(treeKind, p.tok[0])
	p.addChild(t)
	p.advance()
}

func (p *Parser) token(k token.Kind, ks ...token.Kind) token.Kind {
	return p.tokenPos(0, k, ks...)
}

func (p *Parser) tokenPos(pos int, k token.Kind, ks ...token.Kind) token.Kind {
	if p.tok[pos].Kind != k && !slices.Contains(ks, p.tok[pos].Kind) {
		panic(&syntaxError{expected: append([]token.Kind{k}, ks...), got: p.tok[pos]})
	}
	return p.tok[pos].Kind
}

// advance advances the lexer and put the next comments in p.comments
// and the token after the comments in p.tok.
func (p *Parser) advance() {
	var tok *token.Token
	var comments []*token.Token
	for {
		tok = p.l.Next()
		if tok.Kind == token.KindSQLComment || tok.Kind == token.KindCComment {
			comments = append(comments, tok)
		} else if tok.Kind != token.KindWhiteSpace {
			if len(comments) > 0 {
				p.comments[tok] = comments
			}
			copy(p.tok[:], p.tok[1:])
			p.tok[len(p.tok)-1] = tok
			break
		}
	}
}
