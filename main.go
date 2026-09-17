package main

import (
	"fmt"
	"pubql/compiler/analyzer"
	"pubql/compiler/parser"
	queryplanner "pubql/compiler/queryPlanner"

	"github.com/antlr4-go/antlr/v4"
)

func main() {
	inputString := `show kills
for player ben
where kills > 500 or g:damage = 10`

	/*
		   TODO: This kind of logic will move into the compiler module. We will call `compiler.Compile`
		   This will return something like
			CompileResult {
				SQL string
				Diagnostics [] Diagnostic
				Err error
			}
			Err is for any internal errors that may happen in and Diagnostics is for semantic errors and warnings
	*/
	input := antlr.NewInputStream(inputString)

	lexer := parser.NewpgqlLexer(input)
	stream := antlr.NewCommonTokenStream(lexer, antlr.TokenDefaultChannel)

	parser := parser.NewpgqlParser(stream)
	tree := parser.Statement()

	analyzer, err := analyzer.Analyze(tree)
	if err != nil {
		fmt.Println(err)
		return
	}
	queryplanner.PlanQuery(analyzer, tree)
}
