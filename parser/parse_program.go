package parser

import (
	"sato/ast"
	"sato/token"
)

// token列を読んで、次の変換対象の文の形を判定、文が終了するまで構文解析を進める
func (p *Parser) parseStatement() ast.Statement {
	switch p.curToken.Type {
	case token.LET:
		return p.parseLetStatement()
	case token.RETURN:
		return p.parseReturnStatement()
	default:
		return nil
	}
}

// token列を構文木に変換する、事前にtoken列をParserクラスに渡す必要あり
func (p *Parser) ParseProgram() *ast.Program {
	program := &ast.Program{}

	for p.curToken.Type != token.EOF {
		stmt := p.parseStatement()
		if stmt != nil {
			program.Statements = append(program.Statements, stmt)
		}
		p.nextToken()
	}

	return program
}
