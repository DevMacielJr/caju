// Pacote ast define a árvore sintática abstrata (AST) do Caju.
//
// O parser transforma os tokens nesta árvore, e o avaliador a percorre.
// "Abstrata" porque ela guarda só o que importa para a execução: os
// parênteses de agrupamento, por exemplo, não viram nós. A estrutura da
// árvore já diz o que é calculado primeiro.
package ast

import (
	"strings"

	"github.com/DevMacielJr/caju/internal/token"
)

// Node é qualquer nó da árvore.
type Node interface {
	// Pos é a posição usada nas mensagens de erro sobre o nó. Em uma
	// operação como a + b, é a posição do operador.
	Pos() token.Position
	// String mostra o nó com parênteses explícitos, como ((1 + 2) * 3).
	// Serve para os testes e para depuração.
	String() string
}

// Expression é um nó que produz um valor, como 1 + 2 ou f(x).
type Expression interface {
	Node
	expressionNode()
}

// Statement é um nó executado pelo seu efeito, como var x = 1.
type Statement interface {
	Node
	statementNode()
}

// Os métodos expressionNode e statementNode não fazem nada. Eles só existem
// para que o compilador impeça, por exemplo, usar um comando onde se espera
// uma expressão.

// Program é a raiz da árvore: a lista de comandos de um arquivo.
type Program struct {
	Statements []Statement
}

func (p *Program) Pos() token.Position {
	if len(p.Statements) > 0 {
		return p.Statements[0].Pos()
	}
	return token.Position{Line: 1, Column: 1}
}

func (p *Program) String() string {
	lines := make([]string, len(p.Statements))
	for i, s := range p.Statements {
		lines[i] = s.String()
	}
	return strings.Join(lines, "\n")
}

// ExpressionStatement é uma expressão usada como comando, como escreva(x).
type ExpressionStatement struct {
	Expression Expression
}

func (s *ExpressionStatement) statementNode()      {}
func (s *ExpressionStatement) Pos() token.Position { return s.Expression.Pos() }

// String põe parênteses quando a expressão começa com '{' ou 'função'. Sem
// eles, o texto seria lido de volta como um bloco ou uma declaração de
// função, e não como um dicionário ou uma função anônima: ({"a": 1}).
func (s *ExpressionStatement) String() string {
	text := s.Expression.String()
	if strings.HasPrefix(text, "{") || strings.HasPrefix(text, "função") {
		return "(" + text + ")"
	}
	return text
}

// Identifier é o nome de uma variável ou função.
type Identifier struct {
	Token token.Token
	Name  string
}

func (e *Identifier) expressionNode()     {}
func (e *Identifier) Pos() token.Position { return e.Token.Pos }
func (e *Identifier) String() string      { return e.Name }

// IntegerLiteral é um número inteiro escrito no código, como 42.
type IntegerLiteral struct {
	Token token.Token
	Value int64
}

func (e *IntegerLiteral) expressionNode()     {}
func (e *IntegerLiteral) Pos() token.Position { return e.Token.Pos }
func (e *IntegerLiteral) String() string      { return e.Token.Literal }

// FloatLiteral é um número decimal escrito no código, como 3.14.
type FloatLiteral struct {
	Token token.Token
	Value float64
}

func (e *FloatLiteral) expressionNode()     {}
func (e *FloatLiteral) Pos() token.Position { return e.Token.Pos }
func (e *FloatLiteral) String() string      { return e.Token.Literal }

// StringLiteral é um texto escrito no código, como "olá".
type StringLiteral struct {
	Token token.Token
	Value string
}

func (e *StringLiteral) expressionNode()     {}
func (e *StringLiteral) Pos() token.Position { return e.Token.Pos }
func (e *StringLiteral) String() string      { return Quote(e.Value) }

// Quote escreve um texto entre aspas como no código Caju, com os escapes
// que o lexer entende: \n, \t, \r, \" e \\. O resto fica como está. O
// strconv.Quote do Go não serve, porque usa escapes que o Caju não tem,
// como \x01 e \u00ad: o texto não seria lido de volta igual.
func Quote(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch r {
		case '\n':
			b.WriteString(`\n`)
		case '\t':
			b.WriteString(`\t`)
		case '\r':
			b.WriteString(`\r`)
		case '"':
			b.WriteString(`\"`)
		case '\\':
			b.WriteString(`\\`)
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String()
}

// BooleanLiteral é verdadeiro ou falso.
type BooleanLiteral struct {
	Token token.Token
	Value bool
}

func (e *BooleanLiteral) expressionNode()     {}
func (e *BooleanLiteral) Pos() token.Position { return e.Token.Pos }
func (e *BooleanLiteral) String() string {
	if e.Value {
		return "verdadeiro"
	}
	return "falso"
}

// NullLiteral é o valor nulo.
type NullLiteral struct {
	Token token.Token
}

func (e *NullLiteral) expressionNode()     {}
func (e *NullLiteral) Pos() token.Position { return e.Token.Pos }
func (e *NullLiteral) String() string      { return "nulo" }

// PrefixExpression é um operador antes do valor: -x ou não x.
type PrefixExpression struct {
	Token    token.Token // o operador
	Operator token.Type
	Right    Expression
}

func (e *PrefixExpression) expressionNode()     {}
func (e *PrefixExpression) Pos() token.Position { return e.Token.Pos }
func (e *PrefixExpression) String() string {
	op := OperatorText(e.Operator)
	if e.Operator == token.Not {
		op += " " // "não x", e não "nãox"
	}
	return "(" + op + e.Right.String() + ")"
}

// InfixExpression é um operador entre dois valores, como a + b.
type InfixExpression struct {
	Token    token.Token // o operador
	Left     Expression
	Operator token.Type
	Right    Expression
}

func (e *InfixExpression) expressionNode()     {}
func (e *InfixExpression) Pos() token.Position { return e.Token.Pos }
func (e *InfixExpression) String() string {
	return "(" + e.Left.String() + " " + OperatorText(e.Operator) + " " + e.Right.String() + ")"
}

// operatorTexts traz a grafia de cada operador. Os sinônimos sem acento
// viram a forma acentuada: "nao x" aparece como "não x".
var operatorTexts = map[token.Type]string{
	token.Plus:        "+",
	token.Minus:       "-",
	token.Star:        "*",
	token.Slash:       "/",
	token.DoubleSlash: "//",
	token.Percent:     "%",
	token.Equal:       "==",
	token.NotEqual:    "!=",
	token.Less:        "<",
	token.LessEq:      "<=",
	token.Greater:     ">",
	token.GreaterEq:   ">=",
	token.And:         "e",
	token.Or:          "ou",
	token.Not:         "não",
}

// OperatorText devolve a grafia de um operador, como "+" ou "não".
func OperatorText(op token.Type) string {
	if text, ok := operatorTexts[op]; ok {
		return text
	}
	return op.String()
}

// FunctionLiteral é uma função escrita como valor: função(a, b) { ... }.
// A declaração função nome(...) { ... } usa este mesmo nó, dentro de um
// FunctionStatement.
type FunctionLiteral struct {
	Token      token.Token // 'função'
	Parameters []*Identifier
	Body       *BlockStatement
	// Name é o nome da declaração, ou "" se a função for anônima. Serve
	// para as mensagens de erro, como "fatorial espera 1 argumento".
	Name string
}

func (e *FunctionLiteral) expressionNode()     {}
func (e *FunctionLiteral) Pos() token.Position { return e.Token.Pos }
func (e *FunctionLiteral) String() string {
	return "função" + e.signature()
}

// signature mostra os parâmetros e o corpo: (a, b) { ... }.
func (e *FunctionLiteral) signature() string {
	params := make([]string, len(e.Parameters))
	for i, p := range e.Parameters {
		params[i] = p.Name
	}
	return "(" + strings.Join(params, ", ") + ") " + e.Body.String()
}

// CallExpression é uma chamada de função: f(a, b).
type CallExpression struct {
	Token     token.Token // '('
	Function  Expression
	Arguments []Expression
}

func (e *CallExpression) expressionNode() {}

// Pos aponta para o início da expressão chamada, e não para o '(': é o
// que a mensagem "x não é uma função" deve destacar.
func (e *CallExpression) Pos() token.Position { return e.Function.Pos() }
func (e *CallExpression) String() string {
	return e.Function.String() + "(" + joinExpressions(e.Arguments) + ")"
}

// IndexExpression é um acesso por índice ou chave: lista[0], dic["a"].
type IndexExpression struct {
	Token token.Token // '['
	Left  Expression
	Index Expression
}

func (e *IndexExpression) expressionNode()     {}
func (e *IndexExpression) Pos() token.Position { return e.Token.Pos }
func (e *IndexExpression) String() string {
	return e.Left.String() + "[" + e.Index.String() + "]"
}

// ListLiteral é uma lista escrita no código: [1, 2, 3].
type ListLiteral struct {
	Token    token.Token // '['
	Elements []Expression
}

func (e *ListLiteral) expressionNode()     {}
func (e *ListLiteral) Pos() token.Position { return e.Token.Pos }
func (e *ListLiteral) String() string {
	return "[" + joinExpressions(e.Elements) + "]"
}

// DictPair é um par chave: valor de um dicionário.
type DictPair struct {
	Key   Expression
	Value Expression
}

// DictLiteral é um dicionário escrito no código: {"a": 1, "b": 2}. Os pares
// ficam em uma lista, e não em um map, para manter a ordem em que foram
// escritos.
type DictLiteral struct {
	Token token.Token // '{'
	Pairs []DictPair
}

func (e *DictLiteral) expressionNode()     {}
func (e *DictLiteral) Pos() token.Position { return e.Token.Pos }
func (e *DictLiteral) String() string {
	pairs := make([]string, len(e.Pairs))
	for i, pair := range e.Pairs {
		pairs[i] = pair.Key.String() + ": " + pair.Value.String()
	}
	return "{" + strings.Join(pairs, ", ") + "}"
}

func joinExpressions(exprs []Expression) string {
	parts := make([]string, len(exprs))
	for i, e := range exprs {
		parts[i] = e.String()
	}
	return strings.Join(parts, ", ")
}
