package vm

import (
	"fmt"
	"lune/bytecode"
)

type VM struct {
	code  []bytecode.Instruction
	stack []any
	ip    int
}

func New(code []bytecode.Instruction) *VM {
	return &VM{code: code}
}

func (v *VM) Run() {

	for {

		inst := v.code[v.ip]

		switch inst.Op {

		case "PUSH":
			v.stack = append(v.stack, inst.Arg)

		case "PUSH_STR":
			v.stack = append(v.stack, inst.Str)

		case "ADD":

			b := v.pop().(int)
			a := v.pop().(int)

			v.stack = append(v.stack, a+b)

		case "PRINT":

			fmt.Println(v.pop())

		case "HALT":
			return
		}

		v.ip++
	}
}

func (v *VM) pop() any {

	val := v.stack[len(v.stack)-1]

	v.stack = v.stack[:len(v.stack)-1]

	return val
}
