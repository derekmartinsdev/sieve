//go:build js && wasm

package main

import (
	"bytes"
	"encoding/json"
	"syscall/js"

	"github.com/derekmartinsdev/sieve/codegen"
	"github.com/derekmartinsdev/sieve/parser"
)

type result struct {
	Success bool   `json:"success"`
	Output  string `json:"output,omitempty"`
	Error   string `json:"error,omitempty"`
}

func transpile(_ js.Value, args []js.Value) interface{} {
	if len(args) != 1 {
		return marshalResult(result{Success: false, Error: "Missing Sieve source"})
	}

	p := parser.New(args[0].String())
	program := p.ParseProgram()
	program.SourcePath = "playground.sieve"

	if errs := p.Errors(); len(errs) > 0 {
		return marshalResult(result{
			Success: false,
			Error:   errs[0],
		})
	}

	for _, diagnostic := range codegen.ValidateProgram(program) {
		if diagnostic.Severity == "error" {
			return marshalResult(result{
				Success: false,
				Error:   diagnostic.String(),
			})
		}
	}

	var output bytes.Buffer
	if err := codegen.Generate(&output, program); err != nil {
		return marshalResult(result{
			Success: false,
			Error:   err.Error(),
		})
	}

	return marshalResult(result{
		Success: true,
		Output:  output.String(),
	})
}

func marshalResult(value result) string {
	data, err := json.Marshal(value)
	if err != nil {
		return `{"success":false,"error":"Could not encode the transpiler result"}`
	}
	return string(data)
}

func main() {
	js.Global().Set("sieveTranspile", js.FuncOf(transpile))
	select {}
}
