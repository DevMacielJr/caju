package parser

import (
	"fmt"
	"strings"
	"testing"

	"github.com/DevMacielJr/caju/internal/ast"
	"github.com/DevMacielJr/caju/internal/token"
)

// parseOK analisa o código e falha o teste se houver erros.
func parseOK(t *testing.T, src string) *ast.Program {
	t.Helper()
	program, errs := Parse(src)
	if len(errs) > 0 {
		t.Fatalf("%q: erros inesperados: %v", src, errs)
	}
	return program
}

// singleExpression analisa um comando só e devolve a sua expressão.
func singleExpression(t *testing.T, src string) ast.Expression {
	t.Helper()
	program := parseOK(t, src)
	if len(program.Statements) != 1 {
		t.Fatalf("%q: esperava 1 comando, recebeu %d", src, len(program.Statements))
	}
	stmt, ok := program.Statements[0].(*ast.ExpressionStatement)
	if !ok {
		t.Fatalf("%q: esperava *ast.ExpressionStatement, recebeu %T", src, program.Statements[0])
	}
	return stmt.Expression
}

// A árvore impressa com parênteses mostra a ordem de cálculo escolhida.
func TestPrecedence(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		// Aritmética
		{"1 + 2 * 3", "(1 + (2 * 3))"},
		{"1 * 2 + 3", "((1 * 2) + 3)"},
		{"(1 + 2) * 3", "((1 + 2) * 3)"},
		{"1 - 2 - 3", "((1 - 2) - 3)"},
		{"8 / 4 / 2", "((8 / 4) / 2)"},
		{"7 // 2 % 3 * 4", "(((7 // 2) % 3) * 4)"},
		{"a + b / c - d", "((a + (b / c)) - d)"},
		{"((((x))))", "x"},

		// Menos unário
		{"-a", "(-a)"},
		{"-a * b", "((-a) * b)"},
		{"--a", "(-(-a))"},
		{"a - -b", "(a - (-b))"},
		{"-(a + b)", "(-(a + b))"},

		// Comparações
		{"a + 1 < b * 2", "((a + 1) < (b * 2))"},
		{"a < b == c > d", "((a < b) == (c > d))"},
		{"a != b", "(a != b)"},
		{"a <= b", "(a <= b)"},
		{"a >= b", "(a >= b)"},

		// Lógicos: ou < e < não < comparações
		{"a ou b e c", "(a ou (b e c))"},
		{"a e b ou c", "((a e b) ou c)"},
		{"a ou b ou c", "((a ou b) ou c)"},
		{"não a", "(não a)"},
		{"não a == b", "(não (a == b))"},
		{"não a e b", "((não a) e b)"},
		{"não não a", "(não (não a))"},
		{"a e não b ou c", "((a e (não b)) ou c)"},
		{"x > 0 e x < 10 ou y == 1", "(((x > 0) e (x < 10)) ou (y == 1))"},

		// Sinônimos sem acento viram a forma acentuada
		{"nao a", "(não a)"},

		// Literais
		{"verdadeiro", "verdadeiro"},
		{"falso", "falso"},
		{"nulo", "nulo"},
		{`"olá" + "\n"`, `("olá" + "\n")`},
		{"3.14 * 2", "(3.14 * 2)"},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			if got := singleExpression(t, tt.input).String(); got != tt.want {
				t.Errorf("esperava %s, recebeu %s", tt.want, got)
			}
		})
	}
}

func TestLiterals(t *testing.T) {
	if lit, ok := singleExpression(t, "9223372036854775807").(*ast.IntegerLiteral); !ok ||
		lit.Value != 9223372036854775807 {
		t.Errorf("inteiro: recebeu %#v", lit)
	}
	if lit, ok := singleExpression(t, "2.5").(*ast.FloatLiteral); !ok || lit.Value != 2.5 {
		t.Errorf("decimal: recebeu %#v", lit)
	}
	if lit, ok := singleExpression(t, `"a\tb"`).(*ast.StringLiteral); !ok || lit.Value != "a\tb" {
		t.Errorf("texto: recebeu %#v", lit)
	}
	if lit, ok := singleExpression(t, "falso").(*ast.BooleanLiteral); !ok || lit.Value {
		t.Errorf("lógico: recebeu %#v", lit)
	}
	if _, ok := singleExpression(t, "nulo").(*ast.NullLiteral); !ok {
		t.Errorf("nulo: tipo errado")
	}
	if id, ok := singleExpression(t, "ação").(*ast.Identifier); !ok || id.Name != "ação" {
		t.Errorf("nome: recebeu %#v", id)
	}
}

// A posição de uma operação é a do operador: é para lá que a mensagem de
// erro vai apontar, em "não é possível somar texto e inteiro".
func TestPositions(t *testing.T) {
	expr := singleExpression(t, "\n  x + -10")
	infix, ok := expr.(*ast.InfixExpression)
	if !ok {
		t.Fatalf("esperava *ast.InfixExpression, recebeu %T", expr)
	}
	checks := []struct {
		name string
		node ast.Node
		want token.Position
	}{
		{"operador +", infix, token.Position{Line: 2, Column: 5}},
		{"nome x", infix.Left, token.Position{Line: 2, Column: 3}},
		{"menos unário", infix.Right, token.Position{Line: 2, Column: 7}},
	}
	for _, c := range checks {
		if got := c.node.Pos(); got != c.want {
			t.Errorf("%s: esperava %v, recebeu %v", c.name, c.want, got)
		}
	}
}

func TestMultipleStatements(t *testing.T) {
	program := parseOK(t, "1 + 2\n\n;; x\ny * 3;")
	want := "(1 + 2)\nx\n(y * 3)"
	if got := program.String(); got != want {
		t.Errorf("esperava\n%s\nrecebeu\n%s", want, got)
	}
}

func TestEmptyProgram(t *testing.T) {
	for _, src := range []string{"", "\n\n", "# só comentário\n", ";;"} {
		if program := parseOK(t, src); len(program.Statements) != 0 {
			t.Errorf("%q: esperava 0 comandos, recebeu %d", src, len(program.Statements))
		}
	}
}

func TestErrors(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []string // "linha:coluna: trecho da mensagem"
	}{
		{"operador sem lado direito", "1 +",
			[]string{"1:4: esperava uma expressão, encontrou o fim do arquivo"}},
		{"operador no início", "* 2",
			[]string{"1:1: esperava uma expressão, encontrou '*'"}},
		{"falta um operador", "1 2",
			[]string{"1:3: esperava o fim do comando, encontrou o número 2"}},
		{"falta um operador entre nomes", "a b",
			[]string{"1:3: esperava o fim do comando, encontrou o nome 'b'"}},
		{"parêntese sem fechamento", "(1 + 2",
			[]string{"1:7: esperava ')' para fechar o '(' da linha 1, coluna 1, encontrou o fim do arquivo"}},
		{"parênteses vazios", "()",
			[]string{"1:2: esperava uma expressão, encontrou ')'"}},
		{"fechamento sobrando", "1)",
			[]string{"1:2: esperava o fim do comando, encontrou ')'"}},
		{"comparação encadeada", "a < b < c",
			[]string{"1:7: comparações encadeadas não são permitidas"}},
		{"igualdade encadeada", "a == b != c",
			[]string{"1:8: comparações encadeadas não são permitidas"}},
		{"inteiro grande demais", "9223372036854775808",
			[]string{"1:1: número inteiro grande demais"}},
		{"erro do lexer no início", `"abc`,
			[]string{"1:1: texto sem aspas de fechamento"}},
		{"erro do lexer no meio", "1 + @",
			[]string{"1:5: caractere inesperado '@'"}},
		{"erro do lexer depois de um valor", "1 ! 2",
			[]string{"1:3: caractere inesperado '!'. Para negar, use 'não'"}},
		{"palavra-chave no lugar de valor", "1 + enquanto",
			[]string{"1:5: esperava uma expressão, encontrou a palavra reservada 'enquanto'"}},
		{"um erro por linha", "1 +\n* 2\n3 4\nok",
			[]string{
				"2:1: esperava uma expressão, encontrou '*'",
				"3:3: esperava o fim do comando, encontrou o número 4",
			}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, errs := Parse(tt.input)
			if len(errs) != len(tt.want) {
				t.Fatalf("esperava %d erros, recebeu %d: %v", len(tt.want), len(errs), errs)
			}
			for i, err := range errs {
				got := fmt.Sprintf("%d:%d: %s", err.Pos.Line, err.Pos.Column, err.Msg)
				if !strings.HasPrefix(got, tt.want[i]) {
					t.Errorf("erro %d:\nesperava %s\nrecebeu  %s", i, tt.want[i], got)
				}
			}
		})
	}
}

// Depois de um erro, o parser continua e aproveita os comandos válidos.
// Atenção: "1 +" no fim da linha não é um erro, porque a expressão continua
// na linha seguinte (regra do lexer). Por isso o primeiro erro é "+ *".
func TestRecoversAfterError(t *testing.T) {
	program, errs := Parse("1 + * 2\n2 * 3\n(4 5)\n6")
	if len(errs) != 2 {
		t.Fatalf("esperava 2 erros, recebeu %v", errs)
	}
	if got, want := program.String(), "(2 * 3)\n6"; got != want {
		t.Errorf("esperava\n%s\nrecebeu\n%s", want, got)
	}
}

func TestErrorLimit(t *testing.T) {
	_, errs := Parse(strings.Repeat("* 1\n", 50))
	if len(errs) != maxErrors {
		t.Errorf("esperava %d erros, recebeu %d", maxErrors, len(errs))
	}
}

func TestErrorString(t *testing.T) {
	err := Error{Pos: token.Position{Line: 2, Column: 5}, Msg: "algo deu errado"}
	if got, want := err.Error(), "linha 2, coluna 5: algo deu errado"; got != want {
		t.Errorf("esperava %q, recebeu %q", want, got)
	}
}

func Example() {
	program, errs := Parse("1 + 2 * 3 == 7 e não falso")
	fmt.Println(program, errs)
	// Output: (((1 + (2 * 3)) == 7) e (não falso)) []
}

// ParseEntry conta as linhas a partir de outra linha e chama o fim do texto
// de "o fim da entrada", como o REPL precisa.
func TestParseEntry(t *testing.T) {
	_, errs := ParseEntry("1\n(2", 5)
	if len(errs) != 1 || errs[0].Pos != (token.Position{Line: 6, Column: 3}) {
		t.Fatalf("erros: %v", errs)
	}
	if want := "esperava ')' para fechar o '(' da linha 6, coluna 1, encontrou o fim da entrada"; errs[0].Msg != want {
		t.Errorf("mensagem %q, esperava %q", errs[0].Msg, want)
	}
	// O ';' que o lexer insere no fim também é "o fim da entrada"
	_, errs = ParseEntry("var x", 1)
	if len(errs) != 1 || !strings.Contains(errs[0].Msg, "encontrou o fim da entrada") {
		t.Errorf("erros: %v", errs)
	}
	// Parse continua falando de arquivo
	_, errs = Parse("(2")
	if len(errs) != 1 || !strings.HasSuffix(errs[0].Msg, "encontrou o fim do arquivo") {
		t.Errorf("erros: %v", errs)
	}
}

// Aninhamento demais vira um único erro, rápido, em vez de uma recursão que
// derrubaria o processo.
func TestNestingLimit(t *testing.T) {
	deep := maxNesting + 1
	tests := []struct {
		name, src string
	}{
		{"parênteses", strings.Repeat("(", deep) + "1" + strings.Repeat(")", deep)},
		{"listas", strings.Repeat("[", deep) + strings.Repeat("]", deep)},
		{"operadores em sequência", "1" + strings.Repeat(" + 1", deep)},
		{"prefixos", strings.Repeat("-", deep) + "1"},
		{"blocos", strings.Repeat("{ ", deep) + strings.Repeat("} ", deep)},
		{"se dentro de se", strings.Repeat("se verdadeiro { ", deep) + strings.Repeat("} ", deep)},
		{"um milhão de parênteses", strings.Repeat("(", 1_000_000)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, errs := Parse(tt.src)
			if len(errs) != 1 || !strings.HasPrefix(errs[0].Msg, "o código está aninhado demais") {
				t.Errorf("erros: %v", errs)
			}
		})
	}

	// No limite, ainda funciona
	ok := []string{
		strings.Repeat("(", maxNesting-1) + "1" + strings.Repeat(")", maxNesting-1),
		"1" + strings.Repeat(" + 1", maxNesting-2),
		strings.Repeat("{ ", maxNesting) + strings.Repeat("} ", maxNesting),
	}
	for _, src := range ok {
		if _, errs := Parse(src); len(errs) > 0 {
			t.Errorf("%.30q...: %v", src, errs)
		}
	}
	// Mil comandos seguidos não são aninhamento
	if _, errs := Parse(strings.Repeat("x = (1 + 2)\n", 5000)); len(errs) > 0 {
		t.Errorf("comandos seguidos: %v", errs)
	}
}

// Casos que a cobertura mostrou sem teste no próprio pacote.
func TestMoreParserCases(t *testing.T) {
	// O limite atingido bem no operador, e não num parêntese
	src := strings.Repeat("(", maxNesting-1) + "1 + 1" + strings.Repeat(")", maxNesting-1)
	if _, errs := Parse(src); len(errs) != 1 || !strings.HasPrefix(errs[0].Msg, "o código está aninhado demais") {
		t.Errorf("limite no operador: %v", errs)
	}

	// Dicionário em várias linhas
	program, errs := Parse("var d = {\n  \"a\": 1,\n\n  \"b\": 2,\n}")
	if len(errs) > 0 || program.String() != `var d = {"a": 1, "b": 2}` {
		t.Errorf("dicionário em várias linhas: %v %v", program, errs)
	}

	tests := []struct{ src, want string }{
		{"1" + strings.Repeat("0", 400) + ".0", "número decimal grande demais: 1000"},
		{`var x "a"`, `esperava '=' depois de 'var x', encontrou o texto "a"`},
		{"var x\n1", "esperava '=' depois de 'var x', encontrou o fim da linha"},
		{"var x;", "esperava '=' depois de 'var x', encontrou ';'"},
	}
	for _, tt := range tests {
		_, errs := Parse(tt.src)
		if len(errs) == 0 || !strings.HasPrefix(errs[0].Msg, tt.want) {
			t.Errorf("%.30q: esperava %q, recebeu %v", tt.src, tt.want, errs)
		}
	}
}
