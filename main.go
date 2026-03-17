package main

import (
	"fmt"
	"os"

	"lune/compiler"
	"lune/lexer"
	"lune/parser"
	"lune/vm"
)

func main() {

	if len(os.Args) < 2 {
		fmt.Println("usage: lune <file>")
		return
	}

	file := os.Args[1]

	data, err := os.ReadFile(file)
	if err != nil {
		panic(err)
	}

	source := string(data)

	l := lexer.New(source)
	tokens := l.Tokenize()

	p := parser.New(tokens)
	ast := p.Parse()

	c := compiler.New()
	bytecode := c.Compile(ast)

	v := vm.New(bytecode)
	v.Run()
}
