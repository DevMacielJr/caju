package parser

import (
	"fmt"
	"strings"
	"testing"

	"github.com/DevMacielJr/caju/internal/ast"
)

// A árvore impressa (String) de cada programa, um comando por linha.
func TestStatements(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		// var e atribuição
		{"var", "var x = 1 + 2", "var x = (1 + 2)"},
		{"atribuição", "x = x * 2", "x = (x * 2)"},
		{"atribuição por índice", "lista[0] = 5", "lista[0] = 5"},
		{"atribuição em dicionário", `pessoa["idade"] = 21`, `pessoa["idade"] = 21`},

		// Chamadas, índices e coleções
		{"chamada", "escreva(1, x + 2)", "escreva(1, (x + 2))"},
		{"chamada sem argumentos", "f()", "f()"},
		{"chamada encadeada", "f(1)(2)", "f(1)(2)"},
		{"menos antes da chamada", "-f(x)", "(-f(x))"},
		{"índice", "m[i][j] + 1", "(m[i][j] + 1)"},
		{"menos antes do índice", "-a[0]", "(-a[0])"},
		{"chamada de índice", "fs[0](x)", "fs[0](x)"},
		{"lista", "[1, 2 * 3, [4]]", "[1, (2 * 3), [4]]"},
		{"lista vazia", "[]", "[]"},
		{"vírgula no fim", "[1, 2,]", "[1, 2]"},
		{"lista em várias linhas", "[\n  1,\n  2\n]", "[1, 2]"},
		{"dicionário", `var d = {"a": 1, "b": [2]}`, `var d = {"a": 1, "b": [2]}`},
		{"dicionário vazio", "var d = {}", "var d = {}"},
		{"dicionário em várias linhas", "var d = {\n  \"a\": 1,\n  \"b\": 2,\n}",
			`var d = {"a": 1, "b": 2}`},

		// Blocos e controle de fluxo
		{"bloco", "{ x = 1\n y = 2 }", "{ x = 1; y = 2 }"},
		{"bloco vazio", "{}", "{ }"},
		{"se", "se x > 0 { escreva(x) }", "se (x > 0) { escreva(x) }"},
		{"se senão na mesma linha", "se a { 1 } senão { 2 }", "se a { 1 } senão { 2 }"},
		{"se senão na linha seguinte", "se a {\n  1\n}\nsenão {\n  2\n}",
			"se a { 1 } senão { 2 }"},
		{"senão com linha em branco e comentário", "se a { 1 }\n\n# outro caso\nsenao { 2 }",
			"se a { 1 } senão { 2 }"},
		{"senão se", "se a { 1 } senão se b { 2 } senão { 3 }",
			"se a { 1 } senão se b { 2 } senão { 3 }"},
		{"se seguido de outro comando", "se a { 1 }\nx = 2", "se a { 1 }\nx = 2"},
		{"enquanto", "enquanto i < 10 { i = i + 1 }", "enquanto (i < 10) { i = (i + 1) }"},
		{"para", "para n em [1, 2] { escreva(n) }", "para n em [1, 2] { escreva(n) }"},
		{"pare e continue", "enquanto verdadeiro { se a { pare }\n continue }",
			"enquanto verdadeiro { se a { pare }; continue }"},

		// Funções
		{"declaração", "função soma(a, b) { retorne a + b }",
			"função soma(a, b) { retorne (a + b) }"},
		{"sinônimo sem acento", "funcao f() { retorne }", "função f() { retorne }"},
		{"função anônima", "var dobro = função(x) { retorne x * 2 }",
			"var dobro = função(x) { retorne (x * 2) }"},
		{"parâmetros com vírgula no fim", "função f(\n  a,\n  b,\n) {}", "função f(a, b) { }"},
		{"closure", "função contador() {\n  var n = 0\n  retorne função() {\n    n = n + 1\n    retorne n\n  }\n}",
			"função contador() { var n = 0; retorne função() { n = (n + 1); retorne n } }"},
		{"função como argumento em várias linhas", "aplique(função(x) {\n  retorne x\n}, 3)",
			"aplique(função(x) { retorne x }, 3)"},
		{"retorne dentro de laço dentro de função",
			"função f() { enquanto verdadeiro { retorne 1 } }",
			"função f() { enquanto verdadeiro { retorne 1 } }"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := parseOK(t, tt.input).String(); got != tt.want {
				t.Errorf("esperava\n%s\nrecebeu\n%s", tt.want, got)
			}
		})
	}
}

// A declaração guarda o nome da função, usado nas mensagens de erro da
// execução, como "fatorial espera 1 argumento".
func TestFunctionName(t *testing.T) {
	program := parseOK(t, "função fatorial(n) { retorne n }\nvar f = função() {}")
	decl := program.Statements[0].(*ast.FunctionStatement)
	if decl.Function.Name != "fatorial" {
		t.Errorf("declaração: esperava o nome fatorial, recebeu %q", decl.Function.Name)
	}
	anon := program.Statements[1].(*ast.VarStatement).Value.(*ast.FunctionLiteral)
	if anon.Name != "" {
		t.Errorf("função anônima: esperava nome vazio, recebeu %q", anon.Name)
	}
}

func TestStatementErrors(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []string // "linha:coluna: início da mensagem"
	}{
		{"var sem nome", "var = 1",
			[]string{"1:5: esperava um nome depois de 'var', encontrou '='"}},
		{"var com palavra reservada", "var se = 1",
			[]string{"1:5: esperava um nome depois de 'var', encontrou a palavra reservada 'se'"}},
		{"var sem valor", "var x",
			[]string{"1:6: esperava '=' depois de 'var x', encontrou o fim do arquivo. " +
				"Toda variável começa com um valor, como var x = nulo"}},
		{"atribuição inválida", "1 + 2 = 3",
			[]string{"1:7: não é possível atribuir um valor a (1 + 2)"}},
		{"atribuição a chamada", "f() = 3",
			[]string{"1:5: não é possível atribuir um valor a f()"}},
		{"= no lugar de ==", "se x = 1 { }",
			[]string{"1:6: esperava '{' depois da condição do 'se', encontrou '='. Para comparar, use '=='"}},
		{"se sem chaves", "se x escreva(x)",
			[]string{"1:6: esperava '{' depois da condição do 'se', encontrou o nome 'escreva'"}},
		{"senão sozinho", "senão { }",
			[]string{"1:1: 'senão' sem um 'se' antes"}},
		{"senão depois de ';' explícito", "se a { };\nsenão { }",
			[]string{"2:1: 'senão' sem um 'se' antes"}},
		{"senão sem bloco", "se a { } senão x",
			[]string{"1:16: esperava '{' ou 'se' depois de 'senão', encontrou o nome 'x'"}},
		{"bloco sem fechamento", "se a {\n  x = 1\n",
			[]string{"3:1: esperava '}' para fechar o '{' da linha 1, coluna 6, encontrou o fim do arquivo"}},
		{"fechamento sobrando", "x = 1\n}",
			[]string{"2:1: '}' sem um '{' correspondente"}},
		{"comando depois do bloco na mesma linha", "se a { } x = 1",
			[]string{"1:10: esperava o fim do comando, encontrou o nome 'x'"}},
		{"para sem variável", "para em lista { }",
			[]string{"1:6: esperava o nome da variável depois de 'para', " +
				"encontrou a palavra reservada 'em'. Exemplo: para item em lista { ... }"}},
		{"para sem em", "para x lista { }",
			[]string{"1:8: esperava 'em' depois de 'para x', encontrou o nome 'lista'"}},
		{"pare fora de laço", "pare",
			[]string{"1:1: 'pare' só pode ser usado dentro de um laço (enquanto ou para)"}},
		{"continue fora de laço", "se a { continue }",
			[]string{"1:8: 'continue' só pode ser usado dentro de um laço"}},
		{"pare em função dentro de laço", "enquanto a { var f = função() { pare } }",
			[]string{"1:33: 'pare' só pode ser usado dentro de um laço"}},
		{"retorne fora de função", "retorne 1",
			[]string{"1:1: 'retorne' só pode ser usado dentro de uma função"}},
		{"parâmetro repetido", "função f(a, a) { }",
			[]string{"1:13: o parâmetro 'a' aparece mais de uma vez"}},
		{"parâmetro inválido", "função f(1) { }",
			[]string{"1:10: esperava o nome de um parâmetro, encontrou o número 1"}},
		{"função sem corpo", "função f()",
			[]string{"1:11: esperava '{' para abrir o corpo da função, encontrou o fim do arquivo"}},
		{"lista sem fechamento", "[1, 2",
			[]string{"1:6: esperava ']' na lista, encontrou o fim do arquivo"}},
		{"chamada sem fechamento", "f(1 2)",
			[]string{"1:5: esperava ')' na chamada, encontrou o número 2"}},
		{"índice sem fechamento", "a[1",
			[]string{"1:4: esperava ']' para fechar o índice, encontrou o fim do arquivo"}},
		{"dicionário sem dois-pontos", `var d = {"a" 1}`,
			[]string{"1:14: esperava ':' depois da chave do dicionário, encontrou o número 1"}},
		{"dicionário sem fechamento", `var d = {"a": 1`,
			[]string{"1:16: esperava '}' para fechar o dicionário, encontrou o fim do arquivo"}},
		{"erro do lexer depois de um valor", "x = 1 @",
			[]string{"1:7: caractere inesperado '@'"}},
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

// Um erro dentro de um bloco não pode "vazar" para fora dele: o parser
// continua no próximo comando do bloco e reconhece o '}' de fechamento.
func TestRecoveryInsideBlocks(t *testing.T) {
	src := `função f() {
    x = 1 +
    var = 2
    retorne 3
}
escreva(f())
se a { x = } senão { y = 1 }
z = 4`
	program, errs := Parse(src)
	if len(errs) != 2 {
		t.Fatalf("esperava 2 erros, recebeu %d: %v", len(errs), errs)
	}
	// "x = 1 +" continua na linha seguinte, então o erro aparece no 'var'
	if errs[0].Pos.Line != 3 || errs[1].Pos.Line != 7 {
		t.Errorf("erros nas linhas erradas: %v", errs)
	}
	// O erro em "x = }" fica contido no bloco, e o 'se' inteiro é aproveitado
	want := "função f() { retorne 3 }\nescreva(f())\nse a { } senão { y = 1 }\nz = 4"
	if got := program.String(); got != want {
		t.Errorf("esperava\n%s\nrecebeu\n%s", want, got)
	}
}

// Uma função escrita no meio de um comando com erro é pulada por inteiro:
// o '}' dela não deve ser confundido com o fim do bloco de fora.
func TestRecoverySkipsNestedBlocks(t *testing.T) {
	src := "se a {\n  1 2 função() { x }\n  y\n}\nz"
	program, errs := Parse(src)
	if len(errs) != 1 {
		t.Fatalf("esperava 1 erro, recebeu %v", errs)
	}
	if got, want := program.String(), "se a { y }\nz"; got != want {
		t.Errorf("esperava\n%s\nrecebeu\n%s", want, got)
	}
}

// Analisa cada prefixo de um programa, como o código pela metade enquanto
// alguém digita. O parser pode relatar erros, mas não pode entrar em pânico
// nem em laço infinito. O FuzzParser (fuzz_test.go) confere o mesmo para
// entradas quaisquer.
func TestPrefixesDoNotPanic(t *testing.T) {
	src := `função fatorial(n) {
    se n <= 1 { retorne 1 } senão se n == 2 { retorne 2 }
    senão { retorne n * fatorial(n - 1) }
}
var d = {"a": [1, 2.5, "x"], "f": função(x) { retorne -x }}
para i em intervalo(0, 10) {
    enquanto não falso ou i // 2 % 3 != 0 { pare }
    continue
}
d["a"][0] = (1 + 2) * 3
`
	for i := range len(src) + 1 {
		Parse(src[:i])
	}
}
