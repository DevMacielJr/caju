package ast

import (
	"strings"

	"github.com/DevMacielJr/caju/internal/token"
)

// VarStatement declara uma variável: var x = 1.
type VarStatement struct {
	Token token.Token // 'var'
	Name  *Identifier
	Value Expression
}

func (s *VarStatement) statementNode()      {}
func (s *VarStatement) Pos() token.Position { return s.Token.Pos }
func (s *VarStatement) String() string {
	return "var " + s.Name.Name + " = " + s.Value.String()
}

// AssignStatement muda o valor de uma variável ou de um elemento:
// x = 2 ou lista[0] = 2. No Caju, atribuição é um comando, e não uma
// expressão. Assim, "se x = 1" é um erro de sintaxe, e não um bug
// silencioso, como em C.
type AssignStatement struct {
	Token  token.Token // '='
	Target Expression  // *Identifier ou *IndexExpression
	Value  Expression
}

func (s *AssignStatement) statementNode()      {}
func (s *AssignStatement) Pos() token.Position { return s.Token.Pos }
func (s *AssignStatement) String() string {
	return s.Target.String() + " = " + s.Value.String()
}

// BlockStatement é uma sequência de comandos entre chaves.
type BlockStatement struct {
	Token      token.Token // '{'
	Statements []Statement
}

func (s *BlockStatement) statementNode()      {}
func (s *BlockStatement) Pos() token.Position { return s.Token.Pos }

// String mostra o bloco em uma linha só: { a; b }.
func (s *BlockStatement) String() string {
	if len(s.Statements) == 0 {
		return "{ }"
	}
	parts := make([]string, len(s.Statements))
	for i, stmt := range s.Statements {
		parts[i] = stmt.String()
	}
	return "{ " + strings.Join(parts, "; ") + " }"
}

// IfStatement é se condição { ... } senão { ... }.
type IfStatement struct {
	Token       token.Token // 'se'
	Condition   Expression
	Consequence *BlockStatement
	// Alternative é nil (sem senão), um *BlockStatement (senão { ... }) ou
	// outro *IfStatement (senão se ...).
	Alternative Statement
}

func (s *IfStatement) statementNode()      {}
func (s *IfStatement) Pos() token.Position { return s.Token.Pos }
func (s *IfStatement) String() string {
	out := "se " + s.Condition.String() + " " + s.Consequence.String()
	if s.Alternative != nil {
		out += " senão " + s.Alternative.String()
	}
	return out
}

// WhileStatement é enquanto condição { ... }.
type WhileStatement struct {
	Token     token.Token // 'enquanto'
	Condition Expression
	Body      *BlockStatement
}

func (s *WhileStatement) statementNode()      {}
func (s *WhileStatement) Pos() token.Position { return s.Token.Pos }
func (s *WhileStatement) String() string {
	return "enquanto " + s.Condition.String() + " " + s.Body.String()
}

// ForStatement é para item em coleção { ... }.
type ForStatement struct {
	Token    token.Token // 'para'
	Variable *Identifier
	Iterable Expression
	Body     *BlockStatement
}

func (s *ForStatement) statementNode()      {}
func (s *ForStatement) Pos() token.Position { return s.Token.Pos }
func (s *ForStatement) String() string {
	return "para " + s.Variable.Name + " em " + s.Iterable.String() + " " + s.Body.String()
}

// FunctionStatement declara uma função com nome: função f(x) { ... }.
// Equivale a var f = função(x) { ... }, mas deixa a intenção mais clara.
type FunctionStatement struct {
	Name     *Identifier
	Function *FunctionLiteral
}

func (s *FunctionStatement) statementNode()      {}
func (s *FunctionStatement) Pos() token.Position { return s.Function.Pos() }
func (s *FunctionStatement) String() string {
	return "função " + s.Name.Name + s.Function.signature()
}

// ReturnStatement é retorne ou retorne valor.
type ReturnStatement struct {
	Token token.Token // 'retorne'
	Value Expression  // nil em "retorne" sozinho, que devolve nulo
}

func (s *ReturnStatement) statementNode()      {}
func (s *ReturnStatement) Pos() token.Position { return s.Token.Pos }
func (s *ReturnStatement) String() string {
	if s.Value == nil {
		return "retorne"
	}
	return "retorne " + s.Value.String()
}

// BreakStatement é pare: sai do laço.
type BreakStatement struct {
	Token token.Token
}

func (s *BreakStatement) statementNode()      {}
func (s *BreakStatement) Pos() token.Position { return s.Token.Pos }
func (s *BreakStatement) String() string      { return "pare" }

// ContinueStatement é continue: vai para a próxima volta do laço.
type ContinueStatement struct {
	Token token.Token
}

func (s *ContinueStatement) statementNode()      {}
func (s *ContinueStatement) Pos() token.Position { return s.Token.Pos }
func (s *ContinueStatement) String() string      { return "continue" }
