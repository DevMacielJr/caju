package ast

import (
	"testing"

	"github.com/DevMacielJr/caju/internal/token"
)

func at(line, column int) token.Token {
	return token.Token{Pos: token.Position{Line: line, Column: column}}
}

func TestString(t *testing.T) {
	x := &Identifier{Token: at(1, 1), Name: "x"}
	tests := []struct {
		node Node
		want string
	}{
		{x, "x"},
		{&IntegerLiteral{Token: token.Token{Literal: "42"}, Value: 42}, "42"},
		{&FloatLiteral{Token: token.Token{Literal: "2.5"}, Value: 2.5}, "2.5"},
		{&StringLiteral{Value: "diz \"oi\"\n"}, `"diz \"oi\"\n"`},
		{&BooleanLiteral{Value: true}, "verdadeiro"},
		{&BooleanLiteral{Value: false}, "falso"},
		{&NullLiteral{}, "nulo"},
		{&PrefixExpression{Operator: token.Minus, Right: x}, "(-x)"},
		{&PrefixExpression{Operator: token.Not, Right: x}, "(não x)"},
		{&InfixExpression{Left: x, Operator: token.DoubleSlash, Right: x}, "(x // x)"},
		{&ExpressionStatement{Expression: x}, "x"},
		{&Program{Statements: []Statement{
			&ExpressionStatement{Expression: x},
			&ExpressionStatement{Expression: &NullLiteral{}},
		}}, "x\nnulo"},
	}
	for _, tt := range tests {
		if got := tt.node.String(); got != tt.want {
			t.Errorf("%T: esperava %s, recebeu %s", tt.node, tt.want, got)
		}
	}
}

func TestPos(t *testing.T) {
	x := &Identifier{Token: at(3, 7), Name: "x"}
	nodes := []Node{
		x,
		&IntegerLiteral{Token: at(3, 7)},
		&FloatLiteral{Token: at(3, 7)},
		&StringLiteral{Token: at(3, 7)},
		&BooleanLiteral{Token: at(3, 7)},
		&NullLiteral{Token: at(3, 7)},
		&PrefixExpression{Token: at(3, 7), Right: x},
		&InfixExpression{Token: at(3, 7), Left: x, Right: x},
		&ExpressionStatement{Expression: x},
		&Program{Statements: []Statement{&ExpressionStatement{Expression: x}}},
	}
	want := token.Position{Line: 3, Column: 7}
	for _, n := range nodes {
		if got := n.Pos(); got != want {
			t.Errorf("%T: esperava %v, recebeu %v", n, want, got)
		}
	}
	// Um programa vazio aponta para o início do arquivo
	if got := (&Program{}).Pos(); got != (token.Position{Line: 1, Column: 1}) {
		t.Errorf("programa vazio: recebeu %v", got)
	}
}

func TestOperatorText(t *testing.T) {
	if got := OperatorText(token.Not); got != "não" {
		t.Errorf("não: recebeu %q", got)
	}
	// Um tipo que não é operador cai no nome do token
	if got := OperatorText(token.Comma); got != "','" {
		t.Errorf("vírgula: recebeu %q", got)
	}
}

func TestStringStatementsAndCollections(t *testing.T) {
	x := &Identifier{Name: "x"}
	one := &IntegerLiteral{Token: token.Token{Literal: "1"}}
	body := &BlockStatement{Statements: []Statement{
		&ReturnStatement{Value: x},
	}}
	fn := &FunctionLiteral{Parameters: []*Identifier{x, {Name: "y"}}, Body: body}
	tests := []struct {
		node Node
		want string
	}{
		{&VarStatement{Name: x, Value: one}, "var x = 1"},
		{&AssignStatement{Target: &IndexExpression{Left: x, Index: one}, Value: one}, "x[1] = 1"},
		{&BlockStatement{}, "{ }"},
		{&BlockStatement{Statements: []Statement{&BreakStatement{}, &ContinueStatement{}}},
			"{ pare; continue }"},
		{&IfStatement{Condition: x, Consequence: &BlockStatement{}}, "se x { }"},
		{&IfStatement{Condition: x, Consequence: &BlockStatement{},
			Alternative: &BlockStatement{}}, "se x { } senão { }"},
		{&WhileStatement{Condition: x, Body: &BlockStatement{}}, "enquanto x { }"},
		{&ForStatement{Variable: x, Iterable: &ListLiteral{}, Body: &BlockStatement{}},
			"para x em [] { }"},
		{&ReturnStatement{}, "retorne"},
		{fn, "função(x, y) { retorne x }"},
		{&FunctionStatement{Name: &Identifier{Name: "f"}, Function: fn},
			"função f(x, y) { retorne x }"},
		{&CallExpression{Function: x, Arguments: []Expression{one, x}}, "x(1, x)"},
		{&ListLiteral{Elements: []Expression{one, x}}, "[1, x]"},
		{&DictLiteral{}, "{}"},
		{&DictLiteral{Pairs: []DictPair{{Key: x, Value: one}, {Key: one, Value: x}}},
			"{x: 1, 1: x}"},
	}
	for _, tt := range tests {
		if got := tt.node.String(); got != tt.want {
			t.Errorf("%T: esperava %s, recebeu %s", tt.node, tt.want, got)
		}
	}
}

func TestPosStatementsAndCollections(t *testing.T) {
	tok := at(5, 2)
	x := &Identifier{Token: tok, Name: "x"}
	fn := &FunctionLiteral{Token: tok, Body: &BlockStatement{}}
	nodes := []Node{
		&VarStatement{Token: tok},
		&AssignStatement{Token: tok},
		&BlockStatement{Token: tok},
		&IfStatement{Token: tok},
		&WhileStatement{Token: tok},
		&ForStatement{Token: tok},
		&FunctionStatement{Function: fn},
		&ReturnStatement{Token: tok},
		&BreakStatement{Token: tok},
		&ContinueStatement{Token: tok},
		fn,
		// A chamada aponta para o início do que é chamado, e não para o '('
		&CallExpression{Token: at(9, 9), Function: x},
		&IndexExpression{Token: tok},
		&ListLiteral{Token: tok},
		&DictLiteral{Token: tok},
	}
	for _, n := range nodes {
		if got := n.Pos(); got != tok.Pos {
			t.Errorf("%T: esperava %v, recebeu %v", n, tok.Pos, got)
		}
	}
}

func TestQuote(t *testing.T) {
	tests := map[string]string{
		"":                       `""`,
		"ação":                   `"ação"`,
		"a\nb\tc\rd":             `"a\nb\tc\rd"`,
		`aspas " e barra \`:      `"aspas \" e barra \\"`,
		"controle \x01 e \u00ad": "\"controle \x01 e \u00ad\"",
	}
	for in, want := range tests {
		if got := Quote(in); got != want {
			t.Errorf("Quote(%q) = %q, esperava %q", in, got, want)
		}
	}
}

// Um dicionário ou uma função anônima no começo de um comando ganham
// parênteses, para não serem lidos de volta como bloco ou declaração.
func TestExpressionStatementParens(t *testing.T) {
	dict := &DictLiteral{}
	fn := &FunctionLiteral{Body: &BlockStatement{}}
	tests := []struct {
		expr Expression
		want string
	}{
		{dict, "({})"},
		{fn, "(função() { })"},
		{&CallExpression{Function: fn}, "(função() { }())"},
		{&IndexExpression{Left: dict, Index: &IntegerLiteral{Token: token.Token{Literal: "0"}}}, "({}[0])"},
		{&Identifier{Name: "x"}, "x"},
	}
	for _, tt := range tests {
		if got := (&ExpressionStatement{Expression: tt.expr}).String(); got != tt.want {
			t.Errorf("String() = %s, esperava %s", got, tt.want)
		}
	}
}
