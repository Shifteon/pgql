//go:build js && wasm

package main

import (
	"grainql/compiler"
	"syscall/js"

	"github.com/antlr4-go/antlr/v4"
)

func compile(this js.Value, args []js.Value) any {
	if len(args) < 1 {
		return "error: Missing compile argument"
	}
	input := args[0].String()

	stream := antlr.NewInputStream(input)
	res, err := compiler.Compile(stream)
	if err != nil {
		return "Failed to compile!"
	}

	return res
}

func main() {
	js.Global().Set("grainqlCompile", js.FuncOf(compile))

	// keep go alive until the js is done with it
	select {}
}
