package compiler

import (
	"grainql/compiler/analyzer"
	"grainql/compiler/parser"
	querybuilder "grainql/compiler/queryBuilder"
	queryplanner "grainql/compiler/queryPlanner"

	"github.com/antlr4-go/antlr/v4"
)

func Compile(input string) (string, error) {
	inputStream := antlr.NewInputStream(input)

	lexer := parser.NewpgqlLexer(inputStream)
	stream := antlr.NewCommonTokenStream(lexer, antlr.TokenDefaultChannel)

	parser := parser.NewpgqlParser(stream)
	tree := parser.Statement()

	analyzer, err := analyzer.Analyze(tree)
	if err != nil {
		return "", err
	}
	queryPlan := queryplanner.PlanQuery(analyzer, tree)

	sqlString, err := querybuilder.BuildQuery(queryPlan)
	if err != nil {
		return "", err
	}

	return sqlString, nil
}
