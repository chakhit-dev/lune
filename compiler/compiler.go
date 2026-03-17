package compiler

import (
	"lune/bytecode"
	"lune/parser"
)

type Compiler struct{}

func New() *Compiler {
	return &Compiler{}
}

func (c *Compiler) Compile(nodes []parser.Node) []bytecode.Instruction {

	var code []bytecode.Instruction

	for _, node := range nodes {

		print := node.(parser.Print)

		switch expr := print.Expr.(type) {

		case parser.String:

			code = append(code, bytecode.Instruction{
				Op:  "PUSH_STR",
				Str: expr.Value,
			})

		case parser.Add:

			left := expr.Left.(parser.Number).Value
			right := expr.Right.(parser.Number).Value

			code = append(code, bytecode.Instruction{
				Op:  "PUSH",
				Arg: left,
			})

			code = append(code, bytecode.Instruction{
				Op:  "PUSH",
				Arg: right,
			})

			code = append(code, bytecode.Instruction{
				Op: "ADD",
			})
		}

		code = append(code, bytecode.Instruction{
			Op: "PRINT",
		})
	}

	code = append(code, bytecode.Instruction{
		Op: "HALT",
	})

	return code
}
