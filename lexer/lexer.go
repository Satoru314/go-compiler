package lexer

// token生成機

import (
	"sato/calculate"
	"sato/token"
)

// 入力テキストのバイト列、現在見ているバイトのアドレス、次に見るべきバイトのアドレス、現在のバイトのオブジェクトを持つ
type Lexer struct {
	input        string
	position     int
	readPosition int
	ch           byte
}

func New(input string) *Lexer {
	l := &Lexer{input: input}
	l.readChar()
	return l
}

func (l *Lexer) NextToken() token.Token {
	var tok token.Token

	l.skipWhitespace()

	switch l.ch {
	case ';':
		tok = token.NewToken(token.SEMICOLON, l.ch)
	case '(':
		tok = token.NewToken(token.LPAREN, l.ch)
	case ')':
		tok = token.NewToken(token.RPAREN, l.ch)
	case ',':
		tok = token.NewToken(token.COMMA, l.ch)
	case '+':
		tok = token.NewToken(token.PLUS, l.ch)
	case '-':
		tok = token.NewToken(token.MINUS, l.ch)
	case '*':
		tok = token.NewToken(token.ASTERISK, l.ch)
	case '/':
		tok = token.NewToken(token.SLASH, l.ch)
	case '<':
		tok = token.NewToken(token.LT, l.ch)
	case '>':
		tok = token.NewToken(token.GT, l.ch)
	case '{':
		tok = token.NewToken(token.LBRACE, l.ch)
	case '}':
		tok = token.NewToken(token.RBRACE, l.ch)
	case '=':
		if l.pealChar() == '=' {
			ch := l.ch
			l.readChar()
			litelal := string(ch) + string(l.ch)
			tok = token.Token{Type: token.EQ, Literal: litelal}
		} else {
			tok = token.NewToken(token.ASSIGN, l.ch)
		}
	case '!':
		if l.pealChar() == '=' {
			ch := l.ch
			l.readChar()
			litelal := string(ch) + string(l.ch)
			tok = token.Token{Type: token.NOT_EQ, Literal: litelal}
		} else {
			tok = token.NewToken(token.BANG, l.ch)
		}
	case 0:
		tok.Literal = ""
		tok.Type = token.EOF
	default:
		if calculate.IsLetter(l.ch) {
			tok.Literal = l.readIdentifier()
			tok.Type = token.LookupIdent(tok.Literal)
			return tok
		} else if calculate.IsDigit(l.ch) {
			tok.Type = token.INT
			tok.Literal = l.readNumber()
			return tok
		} else {
			tok = token.NewToken(token.ILLEGAL, l.ch)
		}
	}

	l.readChar()
	return tok
}

func (l *Lexer) skipWhitespace() {
	for l.ch == ' ' || l.ch == '\t' || l.ch == '\n' || l.ch == '\r' {
		l.readChar()
	}
}

// 次の文字にアドレスと値を移動する
func (l *Lexer) readChar() {
	// 現在のバイトのアドレスが入力テキストの長さを超えている、場合0
	if l.readPosition >= len(l.input) {
		l.ch = 0
	} else {
		// 次のアドレスにあるデータを取得
		l.ch = l.input[l.readPosition]
	}
	// 現在のアドレスに次のアドレスだったものを入れる
	l.position = l.readPosition
	// 次のバイトのアドレスを示すものをプラス1
	l.readPosition += 1
}

// 次の文字を覗き見
func (l *Lexer) pealChar() byte {
	if l.readPosition >= len(l.input) {
		return 0
	}
	return l.input[l.readPosition]
}

// 文字列が終わるまでバイト列を進める・文字列を取り出す
func (l *Lexer) readIdentifier() string {
	position := l.position
	for calculate.IsLetter(l.ch) {
		l.readChar()
	}
	return l.input[position:l.position]
}

// 数値が終わるまでバイト列を進める・数値を取り出す
func (l *Lexer) readNumber() string {
	position := l.position
	for calculate.IsDigit(l.ch) {
		l.readChar()
	}
	return l.input[position:l.position]
}
