package parser

import "lune/lexer"

type Node interface{}

type Number struct {
	Value int
}

type String struct {
	Value string
}

type Add struct {
	Left  Node
	Right Node
}

type Print struct {
	Expr Node
}

type Parser struct {
	tokens []lexer.Token
	pos    int
}

func New(tokens []lexer.Token) *Parser {
	return &Parser{tokens: tokens}
}

func (p *Parser) Parse() []Node {

	var nodes []Node

	for p.pos < len(p.tokens) {

		if p.tokens[p.pos].Type == "PRINT" {

			if p.tokens[p.pos+2].Type == "STRING" {

				str := p.tokens[p.pos+2].Value
				nodes = append(nodes, Print{String{str}})
				p.pos += 5
				continue
			}

			left := atoi(p.tokens[p.pos+2].Value)
			right := atoi(p.tokens[p.pos+4].Value)

			add := Add{
				Number{left},
				Number{right},
			}

			nodes = append(nodes, Print{add})
			p.pos += 6
		}
	}

	return nodes
}

func atoi(s string) int {

	n := 0

	for _, c := range s {
		n = n*10 + int(c-'0')
	}

	return n
}
