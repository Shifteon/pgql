package testutil

import (
	"grainql/compiler/parser"

	"github.com/antlr4-go/antlr/v4"
)

func buildStream(input string) *antlr.CommonTokenStream {
	inputStream := antlr.NewInputStream(input)
	lexer := parser.NewpgqlLexer(inputStream)
	stream := antlr.NewCommonTokenStream(lexer, antlr.TokenDefaultChannel)
	return stream
}

func CreateStatementContext(input string) *parser.StatementContext {
	stream := buildStream(input)
	p := parser.NewpgqlParser(stream)
	ctx := p.Statement()
	stmtCtx, _ := ctx.(*parser.StatementContext)
	return stmtCtx
}

func CreateForContext(input string) *parser.ForClauseContext {
	stream := buildStream(input)
	p := parser.NewpgqlParser(stream)
	ctx := p.ForClause()
	forCtx, _ := ctx.(*parser.ForClauseContext)
	return forCtx
}

func CreateByContext(input string) *parser.ByClauseContext {
	stream := buildStream(input)
	p := parser.NewpgqlParser(stream)
	ctx := p.ByClause()
	byCtx, _ := ctx.(*parser.ByClauseContext)
	return byCtx
}

func CreateShowContext(input string) *parser.ShowClauseContext {
	stream := buildStream(input)
	p := parser.NewpgqlParser(stream)
	ctx := p.ShowClause()
	showCtx, _ := ctx.(*parser.ShowClauseContext)
	return showCtx
}

func CreateShowFragmentContext(input string) *parser.ShowFragmentContext {
	stream := buildStream(input)
	p := parser.NewpgqlParser(stream)
	ctx := p.ShowFragment()
	fragCtx, _ := ctx.(*parser.ShowFragmentContext)
	return fragCtx
}

func CreateWhereContext(input string) *parser.WhereClauseContext {
	stream := buildStream(input)
	p := parser.NewpgqlParser(stream)
	ctx := p.WhereClause()
	whereCtx, _ := ctx.(*parser.WhereClauseContext)
	return whereCtx
}

func CreatePredicateContext(input string) *parser.PredicateContext {
	stream := buildStream(input)
	p := parser.NewpgqlParser(stream)
	ctx := p.Predicate()
	predCtx, _ := ctx.(*parser.PredicateContext)
	return predCtx
}

func CreateExprContext(expr string) *parser.ExprContext {
	stream := buildStream(expr)
	p := parser.NewpgqlParser(stream)
	ctx := p.Expr()
	exprCtx, _ := ctx.(*parser.ExprContext)
	return exprCtx
}

func CreateScopeContext(scope string) *parser.ScopeContext {
	stream := buildStream(scope)
	p := parser.NewpgqlParser(stream)
	ctx := p.Scope()
	scopeCtx, _ := ctx.(*parser.ScopeContext)
	return scopeCtx
}

func CreateSortByContext(input string) *parser.SortByClauseContext {
	stream := buildStream(input)
	p := parser.NewpgqlParser(stream)
	ctx := p.SortByClause()
	sortCtx, _ := ctx.(*parser.SortByClauseContext)
	return sortCtx
}
