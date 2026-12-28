package parser

import (
	"github.com/DevMacielJr/caju/internal/ast"
	"github.com/DevMacielJr/caju/internal/token"
)

// Convenção das funções de comando: começam com cur no primeiro token do
// comando e terminam com cur no último. Devolvem nil se houver erro.
//
// Atenção a uma armadilha do Go: um ponteiro nil de um tipo concreto, como
// (*ast.BlockStatement)(nil), guardado em uma interface ast.Statement, NÃO é
// igual a nil. Por isso as funções conferem o nil antes de converter.

// ParseProgram analisa todos os comandos até o fim do arquivo. Depois de
// um erro, continua no próximo comando, para relatar vários erros de uma vez.
func (p *Parser) ParseProgram() *ast.Program {
	return &ast.Program{Statements: p.parseStatements(false)}
}

// parseStatements analisa comandos até o fim do arquivo ou, dentro de um
// bloco, até o '}'. Termina com cur no '}' ou no EOF.
func (p *Parser) parseStatements(inBlock bool) []ast.Statement {
	var statements []ast.Statement
	for p.cur.Type != token.EOF && len(p.errors) < maxErrors {
		switch p.cur.Type {
		case token.RBrace:
			if inBlock {
				return statements
			}
			p.errorAt(p.cur.Pos, "'}' sem um '{' correspondente")
			p.next()
			continue
		case token.Semicolon:
			// Um ';' sozinho é um comando vazio
			p.next()
			continue
		default:
		}

		// Profundidade de chaves em que o comando começa. Se ele começa com
		// '{', essa chave já foi contada e pertence ao próprio comando.
		depth := p.braceDepth
		if p.cur.Type == token.LBrace {
			depth--
		}

		stmt := p.parseStatement()
		if stmt != nil && p.expectEndOfStatement() {
			statements = append(statements, stmt)
			p.next() // vai para o ';', '}' ou EOF que encerra o comando
		} else {
			p.synchronize(depth)
		}
	}
	return statements
}

func (p *Parser) parseStatement() ast.Statement {
	// Cada caso confere o nil antes de devolver o ponteiro como ast.Statement
	// (veja o aviso no início do arquivo). "return p.parseVar()" pareceria
	// equivalente, mas devolveria uma interface não nil com um ponteiro nil.
	switch p.cur.Type {
	case token.Var:
		if stmt := p.parseVar(); stmt != nil {
			return stmt
		}
		return nil
	case token.Function:
		// "função nome(" é uma declaração; "função(" é uma expressão
		if p.peek.Type == token.Ident {
			if stmt := p.parseFunctionStatement(); stmt != nil {
				return stmt
			}
			return nil
		}
	case token.Return:
		if stmt := p.parseReturn(); stmt != nil {
			return stmt
		}
		return nil
	case token.Break, token.Continue:
		return p.parseLoopControl()
	case token.If:
		if stmt := p.parseIf(); stmt != nil {
			return stmt
		}
		return nil
	case token.While:
		if stmt := p.parseWhile(); stmt != nil {
			return stmt
		}
		return nil
	case token.For:
		if stmt := p.parseFor(); stmt != nil {
			return stmt
		}
		return nil
	case token.LBrace:
		if stmt := p.parseBlock(); stmt != nil {
			return stmt
		}
		return nil
	case token.Else:
		p.errorAt(p.cur.Pos, "'senão' sem um 'se' antes")
		return nil
	default:
	}
	return p.parseExpressionOrAssign()
}

// expectEndOfStatement confere se o comando termina depois de cur. Pega
// erros como "1 2", em que falta um operador entre os valores.
func (p *Parser) expectEndOfStatement() bool {
	switch p.peek.Type {
	case token.Semicolon, token.RBrace, token.EOF:
		return true
	default:
		p.unexpectedPeek("o fim do comando")
		return false
	}
}

// synchronize descarta tokens até o fim do comando com erro. Assim, um erro
// não provoca uma cascata de erros falsos nos tokens seguintes. depth é a
// profundidade de chaves em que o comando começou.
//
// Termina com cur no ';' que encerra o comando, no '}' do bloco em volta ou
// no EOF. Chaves abertas dentro do comando, como as de um dicionário ou de
// uma função, são puladas por inteiro: o '}' delas não encerra o bloco.
func (p *Parser) synchronize(depth int) {
	for {
		switch {
		case p.cur.Type == token.EOF:
			return
		case p.braceDepth < depth:
			// cur é o '}' do bloco em volta, como em "{ x = }"
			return
		case p.braceDepth == depth && p.cur.Type == token.Semicolon:
			return
		case p.braceDepth == depth && p.peek.Type == token.RBrace:
			// O próximo '}' fecha o bloco em volta: para nele
			p.next()
			return
		default:
			p.next()
		}
	}
}

// parseBlock analisa { comandos }. Começa com cur no '{' e termina no '}'.
func (p *Parser) parseBlock() *ast.BlockStatement {
	base := p.nesting
	defer func() { p.nesting = base }()
	if !p.enter() {
		return nil
	}
	block := &ast.BlockStatement{Token: p.cur}
	p.next()
	block.Statements = p.parseStatements(true)
	if p.cur.Type != token.RBrace {
		p.errorAt(p.cur.Pos, "esperava '}' para fechar o '{' da %v, encontrou %s",
			block.Token.Pos, p.describe(p.cur))
		return nil
	}
	return block
}

// parseVar analisa var nome = valor.
func (p *Parser) parseVar() *ast.VarStatement {
	stmt := &ast.VarStatement{Token: p.cur}
	if p.peek.Type != token.Ident {
		p.unexpectedPeek("um nome depois de 'var'")
		return nil
	}
	p.next()
	stmt.Name = &ast.Identifier{Token: p.cur, Name: p.cur.Literal}

	if p.peek.Type != token.Assign {
		p.unexpectedPeekHint("'=' depois de 'var "+stmt.Name.Name+"'",
			"Toda variável começa com um valor, como var "+stmt.Name.Name+" = nulo")
		return nil
	}
	p.next()
	p.next()
	stmt.Value = p.parseExpression(lowest)
	if stmt.Value == nil {
		return nil
	}
	return stmt
}

// parseExpressionOrAssign analisa um comando que começa com uma expressão:
// uma chamada, como escreva(x), ou uma atribuição, como x = 1. Só depois de
// ler a expressão dá para saber se vem um '='.
func (p *Parser) parseExpressionOrAssign() ast.Statement {
	expr := p.parseExpression(lowest)
	if expr == nil {
		return nil
	}
	if p.peek.Type != token.Assign {
		return &ast.ExpressionStatement{Expression: expr}
	}

	p.next()
	stmt := &ast.AssignStatement{Token: p.cur, Target: expr}
	switch expr.(type) {
	case *ast.Identifier, *ast.IndexExpression:
	default:
		p.errorAt(p.cur.Pos, "não é possível atribuir um valor a %s. "+
			"O lado esquerdo do '=' deve ser uma variável ou um elemento, como x ou lista[0]",
			expr.String())
		return nil
	}
	p.next()
	stmt.Value = p.parseExpression(lowest)
	if stmt.Value == nil {
		return nil
	}
	return stmt
}

// parseCondition analisa a condição de 'se' ou 'enquanto' e o '{' que a
// segue. Termina com cur no '{'.
func (p *Parser) parseCondition(keyword string) ast.Expression {
	cond := p.parseExpression(lowest)
	if cond == nil {
		return nil
	}
	if p.peek.Type == token.Assign {
		p.errorAtPeek("esperava '{' depois da condição do '%s', encontrou '='. "+
			"Para comparar, use '=='", keyword)
		return nil
	}
	if !p.expectPeek(token.LBrace, "depois da condição do '"+keyword+"'") {
		return nil
	}
	return cond
}

// parseIf analisa se condição { ... }, com senão opcional. O 'senão' pode
// vir na mesma linha do '}' ou na seguinte. No segundo caso, o lexer insere
// um ';' antes dele, que é descartado aqui. É a diferença em relação ao Go,
// que exige "} else {" na mesma linha.
func (p *Parser) parseIf() *ast.IfStatement {
	stmt := &ast.IfStatement{Token: p.cur}
	p.next()
	stmt.Condition = p.parseCondition("se")
	if stmt.Condition == nil {
		return nil
	}
	stmt.Consequence = p.parseBlock()
	if stmt.Consequence == nil {
		return nil
	}

	if p.peek.Type == token.Semicolon && p.peek.Literal == "\n" &&
		p.peekSecond().Type == token.Else {
		p.next()
	}
	if p.peek.Type != token.Else {
		return stmt
	}
	p.next()

	switch p.peek.Type {
	case token.If:
		p.next()
		alt := p.parseIf()
		if alt == nil {
			return nil
		}
		stmt.Alternative = alt
	case token.LBrace:
		p.next()
		alt := p.parseBlock()
		if alt == nil {
			return nil
		}
		stmt.Alternative = alt
	default:
		p.unexpectedPeek("'{' ou 'se' depois de 'senão'")
		return nil
	}
	return stmt
}

// parseLoopBody analisa o corpo de um laço, onde 'pare' e 'continue' valem.
func (p *Parser) parseLoopBody() *ast.BlockStatement {
	p.loopDepth++
	defer func() { p.loopDepth-- }()
	return p.parseBlock()
}

// parseWhile analisa enquanto condição { ... }.
func (p *Parser) parseWhile() *ast.WhileStatement {
	stmt := &ast.WhileStatement{Token: p.cur}
	p.next()
	stmt.Condition = p.parseCondition("enquanto")
	if stmt.Condition == nil {
		return nil
	}
	stmt.Body = p.parseLoopBody()
	if stmt.Body == nil {
		return nil
	}
	return stmt
}

// parseFor analisa para item em coleção { ... }.
func (p *Parser) parseFor() *ast.ForStatement {
	stmt := &ast.ForStatement{Token: p.cur}
	if p.peek.Type != token.Ident {
		p.unexpectedPeekHint("o nome da variável depois de 'para'",
			"Exemplo: para item em lista { ... }")
		return nil
	}
	p.next()
	stmt.Variable = &ast.Identifier{Token: p.cur, Name: p.cur.Literal}

	if !p.expectPeek(token.In, "depois de 'para "+stmt.Variable.Name+"'") {
		return nil
	}
	p.next()
	stmt.Iterable = p.parseExpression(lowest)
	if stmt.Iterable == nil {
		return nil
	}
	if !p.expectPeek(token.LBrace, "depois da coleção do 'para'") {
		return nil
	}
	stmt.Body = p.parseLoopBody()
	if stmt.Body == nil {
		return nil
	}
	return stmt
}

// parseFunctionStatement analisa função nome(parâmetros) { ... }.
func (p *Parser) parseFunctionStatement() *ast.FunctionStatement {
	fnToken := p.cur
	p.next()
	name := &ast.Identifier{Token: p.cur, Name: p.cur.Literal}
	fn := p.parseFunction(fnToken)
	if fn == nil {
		return nil
	}
	fn.Name = name.Name
	return &ast.FunctionStatement{Name: name, Function: fn}
}

// parseReturn analisa retorne ou retorne valor.
func (p *Parser) parseReturn() *ast.ReturnStatement {
	stmt := &ast.ReturnStatement{Token: p.cur}
	if !p.inFunction {
		p.errorAt(p.cur.Pos, "'retorne' só pode ser usado dentro de uma função")
		return nil
	}
	switch p.peek.Type {
	case token.Semicolon, token.RBrace, token.EOF:
		return stmt // sem valor: devolve nulo
	default:
	}
	p.next()
	stmt.Value = p.parseExpression(lowest)
	if stmt.Value == nil {
		return nil
	}
	return stmt
}

// parseLoopControl analisa pare e continue.
func (p *Parser) parseLoopControl() ast.Statement {
	if p.loopDepth == 0 {
		p.errorAt(p.cur.Pos, "%s só pode ser usado dentro de um laço (enquanto ou para)",
			p.cur.Type)
		return nil
	}
	if p.cur.Type == token.Break {
		return &ast.BreakStatement{Token: p.cur}
	}
	return &ast.ContinueStatement{Token: p.cur}
}
