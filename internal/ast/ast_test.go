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
