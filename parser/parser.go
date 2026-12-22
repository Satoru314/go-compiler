// parser/parser.go
package parser

import (
	"fmt"
	"sato/lexer"
	"sato/token"
)

// 構文解析
type Parser struct {
	l         *lexer.Lexer
	curToken  token.Token
	peekToken token.Token
	errors    []string
}

func New(l *lexer.Lexer) *Parser {
	p := &Parser{
		l: l,
	}
	// 2つトークンを読み込む。curTokenとpeekTokenの両方がセットされる。
	p.nextToken()
	p.nextToken()
	return p
}

// 次のトークンを取り出す、パーサー用 lexerとの橋渡しはここで持つ
func (p *Parser) nextToken() {
	p.curToken = p.peekToken
	p.peekToken = p.l.NextToken()
}

// 現在のtokenは、、、
func (p *Parser) curTokenIs(t token.TokenType) bool {
	return p.curToken.Type == t
}

// 一つ先のtokenは、、、
func (p *Parser) peekTokenIs(t token.TokenType) bool {
	return p.peekToken.Type == t
}

// 次のtokenを予想、あってたらtokenを進める（この予想システムがいるのかは不明）→やっぱあった方が良さそう、バリデーションと一個進める能力をまとめる
func (p *Parser) expectPeek(t token.TokenType) bool {
	if p.peekTokenIs(t) {
		p.nextToken()
		return true
	} else {
		p.peekError(t)
		return false
	}
}

// 現在のエラー一覧
func (p *Parser) Errors() []string {
	return p.errors
}

// tokenが合わなかった場合にエラーを追加
func (p *Parser) peekError(t token.TokenType) {
	msg := fmt.Sprintf("expected next token to be %s, got %s instead",
		t, p.peekToken.Type)
	p.errors = append(p.errors, msg)
}
