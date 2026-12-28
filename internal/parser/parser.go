// Pacote parser transforma os tokens do lexer em uma árvore sintática.
//
// Os comandos (var, se, enquanto...) usam descida recursiva: cada comando tem
// uma função, que lê os seus tokens na ordem da gramática (veja
// statements.go). As expressões usam um Pratt parser (veja parseExpression):
// cada token tem uma função para quando aparece no início de uma expressão
// (prefixo) e, se for um operador, outra para quando aparece depois de um
// valor (infixo). A precedência dos operadores fica em uma tabela.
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
	callPrec       // f(x) e lista[i]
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
	// '(' e '[' depois de um valor são chamada e índice, os operadores mais
	// fortes: -f(x) é -(f(x)), e não (-f)(x)
	token.LParen:   callPrec,
	token.LBracket: callPrec,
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

// maxNesting limita o aninhamento: parênteses, listas, blocos e operadores
// em sequência. O parser e o avaliador descem um nível da recursão do Go por
// nível do código; com um milhão de '(' a pilha do Go passaria de 1 GB, e o
// processo cairia com um erro fatal, que nem recover() segura. O Python
// recusa mais de 200 parênteses aninhados; 1.000 sobra para código escrito
// por gente.
const maxNesting = 1000

type (
	prefixParseFn func() ast.Expression
	infixParseFn  func(left ast.Expression) ast.Expression
)

// Parser lê os tokens com dois tokens de visão: cur, o atual, e peek, o
// próximo. Só o 'senão' em outra linha precisa olhar dois tokens à frente
// (veja peekSecond).
type Parser struct {
	l    *lexer.Lexer
	cur  token.Token
	peek token.Token
	// ahead guarda tokens já lidos do lexer além de peek
	ahead  []token.Token
	errors []Error

	// braceDepth conta as chaves abertas até cur, inclusive. A recuperação
	// de erros (synchronize) usa essa conta para achar o fim do comando.
	braceDepth int

	// loopDepth conta os laços em volta do ponto atual, e inFunction diz se
	// ele está dentro de uma função. Servem para recusar 'pare' fora de um
	// laço e 'retorne' fora de uma função.
	loopDepth  int
	inFunction bool

	// end é como as mensagens chamam o fim do texto (veja ParseEntry)
	end string

	// nesting é o nível de aninhamento atual (veja maxNesting). Ao passar do
	// limite, aborted faz o parser parar: os tokens seguintes viram EOF, e os
	// níveis abertos terminam sem acrescentar um erro cada um.
	nesting int
	aborted bool

	prefixFns map[token.Type]prefixParseFn
	infixFns  map[token.Type]infixParseFn
}

const endOfFile = "o fim do arquivo"

// New cria um parser que lê os tokens do lexer.
func New(l *lexer.Lexer) *Parser {
	p := &Parser{l: l, end: endOfFile}

	p.prefixFns = map[token.Type]prefixParseFn{
		token.Ident:    p.parseIdentifier,
		token.Int:      p.parseInteger,
		token.Float:    p.parseFloat,
		token.String:   p.parseString,
		token.True:     p.parseBoolean,
		token.False:    p.parseBoolean,
		token.Null:     p.parseNull,
		token.Minus:    p.parsePrefix,
		token.Not:      p.parsePrefix,
		token.LParen:   p.parseGroup,
		token.LBracket: p.parseList,
		token.LBrace:   p.parseDict,
		token.Function: p.parseFunctionLiteral,
	}
	p.infixFns = make(map[token.Type]infixParseFn, len(precedences))
	for typ := range precedences {
		p.infixFns[typ] = p.parseInfix
	}
	p.infixFns[token.LParen] = p.parseCall
	p.infixFns[token.LBracket] = p.parseIndex

	// Lê dois tokens para preencher cur e peek
	p.next()
	p.next()
	return p
}

// Parse é um atalho: analisa o código-fonte inteiro de um arquivo.
func Parse(src string) (*ast.Program, []Error) {
	return parse(src, 1, endOfFile)
}

// ParseEntry analisa uma entrada do REPL. As linhas são contadas a partir
// de firstLine (veja lexer.NewAt), e as mensagens chamam o fim do texto de
// "o fim da entrada": no REPL não há arquivo.
func ParseEntry(src string, firstLine int) (*ast.Program, []Error) {
	return parse(src, firstLine, "o fim da entrada")
}

func parse(src string, firstLine int, end string) (*ast.Program, []Error) {
	p := New(lexer.NewAt(src, firstLine))
	p.end = end
	program := p.ParseProgram()
	return program, p.Errors()
}

// Errors devolve os erros encontrados, na ordem em que aparecem.
func (p *Parser) Errors() []Error {
	return p.errors
}

func (p *Parser) next() {
	if p.aborted {
		p.cur = token.Token{Type: token.EOF, Pos: p.cur.Pos}
		p.peek = p.cur
		return
	}
	p.cur = p.peek
	if len(p.ahead) > 0 {
		p.peek = p.ahead[0]
		p.ahead = p.ahead[1:]
	} else {
		p.peek = p.l.NextToken()
	}
	// Todo token passa por cur exatamente uma vez, então este é o lugar
	// certo para contar as chaves
	switch p.cur.Type {
	case token.LBrace:
		p.braceDepth++
	case token.RBrace:
		p.braceDepth--
	default:
	}
}

// peekSecond devolve o token depois de peek, sem avançar.
func (p *Parser) peekSecond() token.Token {
	if len(p.ahead) == 0 {
		p.ahead = append(p.ahead, p.l.NextToken())
	}
	return p.ahead[0]
}

// expectPeek avança se o próximo token for do tipo esperado. Se não for,
// registra o erro "esperava <tipo> <contexto>, encontrou <token>".
func (p *Parser) expectPeek(typ token.Type, context string) bool {
	if p.peek.Type == typ {
		p.next()
		return true
	}
	p.unexpectedPeek(typ.String() + " " + context)
	return false
}

// unexpectedPeek registra que peek não era o esperado. Um token inválido
// mostra a mensagem do lexer, que é mais específica.
func (p *Parser) unexpectedPeek(expected string) {
	p.unexpectedPeekHint(expected, "")
}

// unexpectedPeekHint é como unexpectedPeek, com uma dica no fim da mensagem.
func (p *Parser) unexpectedPeekHint(expected, hint string) {
	if p.peek.Type == token.Illegal {
		p.errorAtPeek("%s", p.peek.Literal)
		return
	}
	msg := "esperava " + expected + ", encontrou " + p.describe(p.peek)
	if hint != "" {
		msg += ". " + hint
	}
	p.errorAtPeek("%s", msg)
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
	base := p.nesting
	defer func() { p.nesting = base }()
	if !p.enter() {
		return nil
	}
	prefix, ok := p.prefixFns[p.cur.Type]
	if !ok {
		p.noPrefixError()
		return nil
	}
	left := prefix()

	for left != nil && prec < p.peekPrecedence() {
		// Cada operador da sequência põe a expressão um nível mais fundo na
		// árvore: 1 + 2 + 3 é ((1 + 2) + 3). Também conta para o limite
		if !p.enter() {
			return nil
		}
		infix := p.infixFns[p.peek.Type]
		p.next()
		left = infix(left)
	}
	return left
}

// enter desce um nível de aninhamento. Devolve false, depois de registrar o
// erro e abortar a análise, se o limite foi passado. Quem chama restaura
// p.nesting ao sair.
func (p *Parser) enter() bool {
	p.nesting++
	if p.nesting <= maxNesting {
		return true
	}
	if !p.aborted {
		p.errorAt(p.cur.Pos, "o código está aninhado demais: o limite é de %d níveis "+
			"de parênteses, blocos ou operadores em sequência. Divida-o em partes menores", maxNesting)
		p.aborted = true
		p.next()
	}
	return false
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
	p.errorAt(p.cur.Pos, "esperava uma expressão, encontrou %s", p.describe(p.cur))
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
	if !p.expectPeek(token.RParen, fmt.Sprintf("para fechar o '(' da %v", open.Pos)) {
		return nil
	}
	return expr
}

func (p *Parser) parseCall(function ast.Expression) ast.Expression {
	call := &ast.CallExpression{Token: p.cur, Function: function}
	args, ok := p.parseExpressionList(token.RParen, "na chamada")
	if !ok {
		return nil
	}
	call.Arguments = args
	return call
}

func (p *Parser) parseIndex(left ast.Expression) ast.Expression {
	expr := &ast.IndexExpression{Token: p.cur, Left: left}
	p.next()
	expr.Index = p.parseExpression(lowest)
	if expr.Index == nil {
		return nil
	}
	if !p.expectPeek(token.RBracket, "para fechar o índice") {
		return nil
	}
	return expr
}

func (p *Parser) parseList() ast.Expression {
	list := &ast.ListLiteral{Token: p.cur}
	elements, ok := p.parseExpressionList(token.RBracket, "na lista")
	if !ok {
		return nil
	}
	list.Elements = elements
	return list
}

// parseExpressionList analisa expressões separadas por vírgula até o token
// end, como os argumentos de f(a, b) ou os elementos de [1, 2]. Aceita uma
// vírgula no fim, o que facilita listas com um item por linha. Começa com
// cur no '(' ou '[' e termina com cur em end.
func (p *Parser) parseExpressionList(end token.Type, context string) ([]ast.Expression, bool) {
	var list []ast.Expression
	for p.peek.Type != end {
		p.next()
		expr := p.parseExpression(lowest)
		if expr == nil {
			return nil, false
		}
		list = append(list, expr)
		if p.peek.Type != token.Comma {
			break
		}
		p.next()
	}
	if !p.expectPeek(end, context) {
		return nil, false
	}
	return list, true
}

// parseDict analisa {chave: valor, ...}. Dentro de chaves, o lexer insere
// ';' no fim das linhas (são as mesmas chaves dos blocos), então um
// dicionário em várias linhas tem ';' entre os pares. skipLineBreaks os
// descarta.
func (p *Parser) parseDict() ast.Expression {
	dict := &ast.DictLiteral{Token: p.cur}
	p.skipLineBreaks()
	for p.peek.Type != token.RBrace {
		p.next()
		key := p.parseExpression(lowest)
		if key == nil {
			return nil
		}
		if !p.expectPeek(token.Colon, "depois da chave do dicionário") {
			return nil
		}
		p.next()
		value := p.parseExpression(lowest)
		if value == nil {
			return nil
		}
		dict.Pairs = append(dict.Pairs, ast.DictPair{Key: key, Value: value})

		p.skipLineBreaks()
		if p.peek.Type != token.Comma {
			break
		}
		p.next()
		p.skipLineBreaks()
	}
	if !p.expectPeek(token.RBrace, "para fechar o dicionário") {
		return nil
	}
	return dict
}

// skipLineBreaks descarta os ';' que o lexer inseriu em quebras de linha.
// Um ';' escrito no código não é descartado.
func (p *Parser) skipLineBreaks() {
	for p.peek.Type == token.Semicolon && p.peek.Literal == "\n" {
		p.next()
	}
}

// parseFunctionLiteral analisa a função anônima função(a, b) { ... }.
func (p *Parser) parseFunctionLiteral() ast.Expression {
	// Mesmo cuidado com nil e interfaces descrito em statements.go
	if fn := p.parseFunction(p.cur); fn != nil {
		return fn
	}
	return nil
}

// parseFunction analisa (parâmetros) { corpo }, parte comum à função anônima
// e à declaração com nome. Começa com cur no token antes do '(' ('função' ou
// o nome) e termina com cur no '}' do corpo.
func (p *Parser) parseFunction(fnToken token.Token) *ast.FunctionLiteral {
	fn := &ast.FunctionLiteral{Token: fnToken}
	if !p.expectPeek(token.LParen, "para abrir os parâmetros da função") {
		return nil
	}
	params, ok := p.parseParameters()
	if !ok {
		return nil
	}
	fn.Parameters = params

	if !p.expectPeek(token.LBrace, "para abrir o corpo da função") {
		return nil
	}
	// O corpo da função é um contexto novo: um 'pare' lá dentro não sai do
	// laço que está em volta da função, e 'retorne' passa a valer.
	savedLoop, savedFunc := p.loopDepth, p.inFunction
	p.loopDepth, p.inFunction = 0, true
	fn.Body = p.parseBlock()
	p.loopDepth, p.inFunction = savedLoop, savedFunc
	if fn.Body == nil {
		return nil
	}
	return fn
}

// parseParameters analisa (a, b, c). Começa com cur no '(' e termina no ')'.
func (p *Parser) parseParameters() ([]*ast.Identifier, bool) {
	var params []*ast.Identifier
	seen := map[string]bool{}
	for p.peek.Type != token.RParen {
		if p.peek.Type != token.Ident {
			p.unexpectedPeek("o nome de um parâmetro")
			return nil, false
		}
		p.next()
		if seen[p.cur.Literal] {
			p.errorAt(p.cur.Pos, "o parâmetro '%s' aparece mais de uma vez", p.cur.Literal)
			return nil, false
		}
		seen[p.cur.Literal] = true
		params = append(params, &ast.Identifier{Token: p.cur, Name: p.cur.Literal})
		if p.peek.Type != token.Comma {
			break
		}
		p.next()
	}
	if !p.expectPeek(token.RParen, "depois dos parâmetros") {
		return nil, false
	}
	return params, true
}

// errorAt registra um erro. Depois de maxErrors, ou de abortar a análise,
// os erros seguintes são descartados: conferir aqui, e não só entre um
// comando e outro, garante o limite mesmo quando um comando sozinho gera
// vários erros (o fuzzer achou um caso assim).
func (p *Parser) errorAt(pos token.Position, format string, args ...any) {
	if p.aborted || len(p.errors) >= maxErrors {
		return
	}
	p.errors = append(p.errors, Error{Pos: pos, Msg: fmt.Sprintf(format, args...)})
}

func (p *Parser) errorAtPeek(format string, args ...any) {
	p.errorAt(p.peek.Pos, format, args...)
}

// describe descreve um token para as mensagens de erro. Nomes, números e
// textos mostram o próprio valor, que ajuda mais que só a categoria.
func (p *Parser) describe(tok token.Token) string {
	switch {
	case tok.Type == token.Ident:
		return fmt.Sprintf("o nome '%s'", tok.Literal)
	case tok.Type == token.Int || tok.Type == token.Float:
		return fmt.Sprintf("o número %s", tok.Literal)
	case tok.Type == token.String:
		return fmt.Sprintf("o texto %q", tok.Literal)
	case tok.Type == token.Semicolon && tok.Literal == "\n":
		return "o fim da linha"
	case tok.Type == token.Semicolon && tok.Literal == "":
		return p.end
	case tok.Type == token.Semicolon:
		return "';'"
	case tok.Type == token.EOF:
		return p.end
	case tok.Type.IsKeyword():
		return "a palavra reservada " + tok.Type.String()
	default:
		return tok.Type.String()
	}
}
