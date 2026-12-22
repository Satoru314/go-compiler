package main

import (
	"fmt"
	"sato/ast"
	"sato/lexer"
	"sato/parser"
)

func main() {
	input := `
	let x = 5;
	let y = 10;
	let foobar = 838383;
	let cat = "uoooooo";
	`
	l := lexer.New(input)
	p := parser.New(l)
	program := p.ParseProgram()
	for _, s := range program.Statements {
		letStmt, ok := s.(*ast.LetStatement)
		if ok {
			fmt.Println(letStmt)
			fmt.Println(letStmt.Token.Literal, letStmt.Name.Value, letStmt.Value)
		}
	}
	fmt.Println(program)
}
