package main

import (
	"fmt"
	"grainql/compiler"
)

func main() {
	inputString := `show average damage
for team ic
where g:kills > 5`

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
	sqlString, err := compiler.Compile(inputString)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(sqlString)
}
