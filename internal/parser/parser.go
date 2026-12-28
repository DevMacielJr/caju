// Pacote parser transforma os tokens do lexer em uma árvore sintática.
//
// As expressões usam um Pratt parser (veja parseExpression): cada token tem
// uma função para quando aparece no início de uma expressão (prefixo) e,
// se for um operador, outra para quando aparece depois de um valor (infixo).
// A precedência dos operadores fica em uma tabela, e não espalhada em uma
// função de gramática para cada nível.
package parser

import (
	"fmt"
	"strconv"

	"github.com/DevMacielJr/caju/internal/ast"
	"github.com/DevMacielJr/caju/internal/lexer"
	"github.com/DevMacielJr/caju/internal/token"
)

// Níveis de precedência, do mais fraco para o mais forte. Em 1 + 2 * 3,
// o '*' tem precedência maior que o '+' e por isso é calculado primeiro.
const (
	_ int = iota
	lowest
	orPrec         // ou
	andPrec        // e
	notPrec        // não x
	equalityPrec   // == !=
	comparisonPrec // < <= > >=
	sumPrec        // + -
	productPrec    // * / // %
	prefixPrec     // -x
)

// precedences traz a precedência de cada operador infixo. Um token fora da
// tabela tem precedência lowest e, por isso, encerra a expressão.
var precedences = map[token.Type]int{
	token.Or:          orPrec,
	token.And:         andPrec,
	token.Equal:       equalityPrec,
	token.NotEqual:    equalityPrec,
	token.Less:        comparisonPrec,
	token.LessEq:      comparisonPrec,
	token.Greater:     comparisonPrec,
	token.GreaterEq:   comparisonPrec,
	token.Plus:        sumPrec,
	token.Minus:       sumPrec,
	token.Star:        productPrec,
	token.Slash:       productPrec,
	token.DoubleSlash: productPrec,
	token.Percent:     productPrec,
}

// Error é um erro de sintaxe com a sua posição.
type Error struct {
	Pos token.Position
	Msg string
}

func (e Error) Error() string {
	return fmt.Sprintf("%v: %s", e.Pos, e.Msg)
}

// maxErrors limita a lista de erros. Depois de muitos erros seguidos, os
// próximos costumam ser consequência dos primeiros.
const maxErrors = 10

type (
	prefixParseFn func() ast.Expression
	infixParseFn  func(left ast.Expression) ast.Expression
)

// Parser lê os tokens com dois tokens de visão: cur, o atual, e peek, o
// próximo. Olhar um token à frente basta para a gramática do Caju.
type Parser struct {
	l      *lexer.Lexer
	cur    token.Token
	peek   token.Token
	errors []Error

	prefixFns map[token.Type]prefixParseFn
	infixFns  map[token.Type]infixParseFn
}

// New cria um parser que lê os tokens do lexer.
func New(l *lexer.Lexer) *Parser {
	p := &Parser{l: l}

	p.prefixFns = map[token.Type]prefixParseFn{
		token.Ident:  p.parseIdentifier,
		token.Int:    p.parseInteger,
		token.Float:  p.parseFloat,
		token.String: p.parseString,
		token.True:   p.parseBoolean,
		token.False:  p.parseBoolean,
		token.Null:   p.parseNull,
		token.Minus:  p.parsePrefix,
		token.Not:    p.parsePrefix,
		token.LParen: p.parseGroup,
	}
	p.infixFns = make(map[token.Type]infixParseFn, len(precedences))
	for typ := range precedences {
		p.infixFns[typ] = p.parseInfix
	}

	// Lê dois tokens para preencher cur e peek
	p.next()
	p.next()
	return p
}

// Parse é um atalho: analisa o código-fonte inteiro.
func Parse(src string) (*ast.Program, []Error) {
	p := New(lexer.New(src))
	program := p.ParseProgram()
	return program, p.Errors()
}

// Errors devolve os erros encontrados, na ordem em que aparecem.
func (p *Parser) Errors() []Error {
	return p.errors
}

func (p *Parser) next() {
	p.cur = p.peek
	p.peek = p.l.NextToken()
}

// ParseProgram analisa todos os comandos até o fim do arquivo. Depois de
// um erro, continua no próximo comando, para relatar vários erros de uma vez.
func (p *Parser) ParseProgram() *ast.Program {
	program := &ast.Program{}
	for p.cur.Type != token.EOF && len(p.errors) < maxErrors {
		// Um ';' sozinho é um comando vazio
		if p.cur.Type == token.Semicolon {
			p.next()
			continue
		}
		if stmt := p.parseStatement(); stmt != nil {
			program.Statements = append(program.Statements, stmt)
		} else {
			p.synchronize()
		}
		p.next()
	}
	return program
}

// parseStatement analisa um comando a partir de cur. Ao terminar, cur é o
// último token do comando. Devolve nil se houver erro.
func (p *Parser) parseStatement() ast.Statement {
	// Por enquanto, todo comando é uma expressão. var, se, enquanto e os
	// outros comandos chegam na etapa 4.
	return p.parseExpressionStatement()
}

func (p *Parser) parseExpressionStatement() ast.Statement {
	expr := p.parseExpression(lowest)
	if expr == nil {
		return nil
	}
	if !p.expectEndOfStatement() {
		return nil
	}
	return &ast.ExpressionStatement{Expression: expr}
}

// expectEndOfStatement confere se o comando termina depois de cur. Pega
// erros como "1 2", em que falta um operador entre os valores.
func (p *Parser) expectEndOfStatement() bool {
	switch p.peek.Type {
	case token.Semicolon, token.EOF:
		return true
	case token.Illegal:
		p.errorAtPeek("%s", p.peek.Literal)
		return false
	default:
		p.errorAtPeek("esperava o fim do comando, encontrou %s", describe(p.peek))
		return false
	}
}

// synchronize descarta tokens até o fim do comando com erro. Assim, um erro
// não provoca uma cascata de erros falsos nos tokens seguintes.
func (p *Parser) synchronize() {
	for p.cur.Type != token.Semicolon && p.cur.Type != token.EOF {
		p.next()
	}
}

// parseExpression é o coração do Pratt parser.
//
// Ela analisa um valor pela função de prefixo do token atual e, enquanto o
// próximo operador tiver precedência maior que prec, usa esse valor como o
// lado esquerdo da operação. Em 1 + 2 * 3:
//
//  1. lê 1;
//  2. vê '+', com precedência maior que lowest, e analisa o lado direito com
//     a precedência do '+';
//  3. no lado direito, lê 2, vê '*', mais forte que '+', e monta (2 * 3);
//  4. o resultado é (1 + (2 * 3)).
//
// Como o lado direito usa a mesma precedência do operador, operadores do
// mesmo nível associam à esquerda: 1 - 2 - 3 vira ((1 - 2) - 3).
func (p *Parser) parseExpression(prec int) ast.Expression {
	prefix, ok := p.prefixFns[p.cur.Type]
	if !ok {
		p.noPrefixError()
		return nil
	}
	left := prefix()

	for left != nil && prec < p.peekPrecedence() {
		infix := p.infixFns[p.peek.Type]
		p.next()
		left = infix(left)
	}
	return left
}

func (p *Parser) peekPrecedence() int {
	if prec, ok := precedences[p.peek.Type]; ok {
		return prec
	}
	return lowest
}

func (p *Parser) noPrefixError() {
	if p.cur.Type == token.Illegal {
		// O lexer já escreveu a mensagem
		p.errorAt(p.cur.Pos, "%s", p.cur.Literal)
		return
	}
	p.errorAt(p.cur.Pos, "esperava uma expressão, encontrou %s", describe(p.cur))
}

func (p *Parser) parseIdentifier() ast.Expression {
	return &ast.Identifier{Token: p.cur, Name: p.cur.Literal}
}

func (p *Parser) parseInteger() ast.Expression {
	value, err := strconv.ParseInt(p.cur.Literal, 10, 64)
	if err != nil {
		// O único erro possível aqui é um número grande demais: o lexer
		// só deixa passar dígitos
		p.errorAt(p.cur.Pos, "número inteiro grande demais: %s. O maior é %d",
			p.cur.Literal, int64(1<<63-1))
		return nil
	}
	return &ast.IntegerLiteral{Token: p.cur, Value: value}
}

func (p *Parser) parseFloat() ast.Expression {
	value, err := strconv.ParseFloat(p.cur.Literal, 64)
	if err != nil {
		p.errorAt(p.cur.Pos, "número decimal grande demais: %s", p.cur.Literal)
		return nil
	}
	return &ast.FloatLiteral{Token: p.cur, Value: value}
}

func (p *Parser) parseString() ast.Expression {
	return &ast.StringLiteral{Token: p.cur, Value: p.cur.Literal}
}

func (p *Parser) parseBoolean() ast.Expression {
	return &ast.BooleanLiteral{Token: p.cur, Value: p.cur.Type == token.True}
}

func (p *Parser) parseNull() ast.Expression {
	return &ast.NullLiteral{Token: p.cur}
}

// parsePrefix analisa -x e não x. O operando é lido com a precedência do
// operador: -a * b vira ((-a) * b), porque o '-' prefixo é mais forte que
// '*'. Já não a == b vira (não (a == b)), porque 'não' é mais fraco que
// '==', como em Python.
func (p *Parser) parsePrefix() ast.Expression {
	expr := &ast.PrefixExpression{Token: p.cur, Operator: p.cur.Type}
	prec := prefixPrec
	if p.cur.Type == token.Not {
		prec = notPrec
	}
	p.next()
	expr.Right = p.parseExpression(prec)
	if expr.Right == nil {
		return nil
	}
	return expr
}

func (p *Parser) parseInfix(left ast.Expression) ast.Expression {
	expr := &ast.InfixExpression{Token: p.cur, Left: left, Operator: p.cur.Type}
	prec := precedences[p.cur.Type]
	p.next()
	expr.Right = p.parseExpression(prec)
	if expr.Right == nil {
		return nil
	}

	// a < b < c parece a matemática, mas seria calculado como (a < b) < c,
	// que compara um lógico com um número. Em vez de um erro confuso na
	// execução, o parser recusa a forma encadeada. O mesmo vale para ==.
	if (prec == comparisonPrec || prec == equalityPrec) && p.peekPrecedence() == prec {
		p.errorAtPeek("comparações encadeadas não são permitidas. " +
			"Em vez de a < b < c, escreva a < b e b < c")
		return nil
	}
	return expr
}

// parseGroup analisa (expressão). Os parênteses não viram um nó: a forma
// da árvore já guarda a ordem de cálculo.
func (p *Parser) parseGroup() ast.Expression {
	open := p.cur
	p.next()
	expr := p.parseExpression(lowest)
	if expr == nil {
		return nil
	}
	if p.peek.Type != token.RParen {
		p.errorAtPeek("esperava ')' para fechar o '(' da %v, encontrou %s",
			open.Pos, describe(p.peek))
		return nil
	}
	p.next()
	return expr
}

func (p *Parser) errorAt(pos token.Position, format string, args ...any) {
	p.errors = append(p.errors, Error{Pos: pos, Msg: fmt.Sprintf(format, args...)})
}

func (p *Parser) errorAtPeek(format string, args ...any) {
	p.errorAt(p.peek.Pos, format, args...)
}

// describe descreve um token para as mensagens de erro. Nomes, números e
// textos mostram o próprio valor, que ajuda mais que só a categoria.
func describe(tok token.Token) string {
	switch tok.Type {
	case token.Ident:
		return fmt.Sprintf("o nome '%s'", tok.Literal)
	case token.Int, token.Float:
		return fmt.Sprintf("o número %s", tok.Literal)
	case token.String:
		return fmt.Sprintf("o texto %q", tok.Literal)
	case token.Semicolon:
		if tok.Literal == "\n" {
			return "o fim da linha"
		}
		return "';'"
	case token.EOF:
		return "o fim do arquivo"
	default:
		return tok.Type.String()
	}
}
