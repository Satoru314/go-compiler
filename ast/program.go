package ast

// 実装クラスその1 プログラムクラス 中に文を配列で持つ、プログラムとはこういうもの
type Program struct {
	Statements []Statement
}

// ツリーの要素であるということを満たすためだけのメソッド、実装に意味はない
func (p *Program) TokenLiteral() string {
	if len(p.Statements) > 0 {
		return p.Statements[0].TokenLiteral()
	} else {
		return ""
	}
}
