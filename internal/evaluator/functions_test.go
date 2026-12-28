package evaluator

import (
	"fmt"
	"strings"
	"testing"

	"github.com/DevMacielJr/caju/internal/object"
	"github.com/DevMacielJr/caju/internal/parser"
	"github.com/DevMacielJr/caju/internal/token"
)

func TestFunctions(t *testing.T) {
	tests := []struct {
		name, input, want string
	}{
		{"declaração e chamada", "função dobro(x) { retorne x * 2 }\ndobro(21)", "42"},
		{"vários parâmetros", "função soma(a, b, c) { retorne a + b + c }\nsoma(1, 2, 3)", "6"},
		{"sem parâmetros", "função cinco() { retorne 5 }\ncinco()", "5"},
		{"sem retorne devolve nulo", "função nada() { var x = 1 }\nnada()", "nulo"},
		{"retorne sozinho devolve nulo", "função f() { retorne }\nf()", "nulo"},
		{"retorne interrompe o corpo", "função f() {\n retorne 1\n retorne 2\n}\nf()", "1"},
		{"retorne de dentro de um laço", `função primeiroMaiorQue(limite) {
    var i = 0
    enquanto verdadeiro {
        i = i + 1
        se i * i > limite { retorne i }
    }
}
primeiroMaiorQue(50)`, "8"},
		{"retorne de dentro de se", "função sinal(n) {\n se n < 0 { retorne -1 }\n se n > 0 { retorne 1 }\n retorne 0\n}\nsinal(-5) + sinal(0) * 10", "-1"},
		{"função anônima em variável", "var triplo = função(x) { retorne 3 * x }\ntriplo(4)", "12"},
		{"chamada imediata", "função() { retorne 7 }()", "7"},
		{"argumentos avaliados antes da chamada", "função id(x) { retorne x }\nid(1 + 2) * id(3)", "9"},
		{"parâmetro esconde a variável de fora", "var x = 1\nfunção f(x) { retorne x }\nf(5) + x", "6"},
		{"variáveis do corpo não vazam", "var y = 1\nfunção f() { var y = 99\n retorne y }\nf() + y", "100"},
		{"função muda variável de fora", "var n = 0\nfunção incremente() { n = n + 1 }\nincremente()\nincremente()\nn", "2"},
		{"valor de uma função", "função f() { }\nf", "<função f>"},
		{"função anônima ganha o nome da variável", "var g = função() { }\ng", "<função g>"},
		{"função anônima sem variável", "função() { }", "<função anônima>"},
		{"função só é igual a ela mesma", "função f() { }\nfunção g() { }\nf == f e f != g", "verdadeiro"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { expectValue(t, tt.input, tt.want) })
	}
}

func TestRecursion(t *testing.T) {
	tests := []struct {
		name, input, want string
	}{
		{"fatorial", "função fatorial(n) {\n se n <= 1 { retorne 1 }\n retorne n * fatorial(n - 1)\n}\nfatorial(20)",
			"2432902008176640000"},
		{"fibonacci", "função fib(n) {\n se n < 2 { retorne n }\n retorne fib(n - 1) + fib(n - 2)\n}\nfib(20)",
			"6765"},
		{"recursão mútua", `função par(n) {
    se n == 0 { retorne verdadeiro }
    retorne impar(n - 1)
}
função impar(n) {
    se n == 0 { retorne falso }
    retorne par(n - 1)
}
par(10) e impar(7)`, "verdadeiro"},
		{"recursão perto do limite", "função desça(n) {\n se n == 0 { retorne 0 }\n retorne desça(n - 1)\n}\n" +
			fmt.Sprintf("desça(%d)", MaxCallDepth-1), "0"},
		{"mdc de Euclides", "função mdc(a, b) {\n se b == 0 { retorne a }\n retorne mdc(b, a % b)\n}\nmdc(1071, 462)",
			"21"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { expectValue(t, tt.input, tt.want) })
	}
}

func TestClosures(t *testing.T) {
	tests := []struct {
		name, input, want string
	}{
		{"contador", `função contador() {
    var total = 0
    retorne função() {
        total = total + 1
        retorne total
    }
}
var proximo = contador()
proximo()
proximo()
proximo()`, "3"},
		{"contadores independentes", `função contador() {
    var total = 0
    retorne função() {
        total = total + 1
        retorne total
    }
}
var a = contador()
var b = contador()
a()
a()
b()
a() * 10 + b()`, "32"},
		{"fábrica de funções", "função somador(n) {\n retorne função(x) { retorne x + n }\n}\nvar mais5 = somador(5)\nmais5(10)",
			"15"},
		{"duas closures dividem a mesma variável", `função conta() {
    var valor = 0
    função soma() { valor = valor + 1 }
    função leia() { retorne valor }
    soma()
    soma()
    retorne leia
}
conta()()`, "2"},
		{"escopo léxico, e não dinâmico", `var x = "global"
função mostre() { retorne x }
função teste() {
    var x = "local"
    retorne mostre()
}
teste()`, `"global"`},
		{"função como argumento", "função aplique(f, x) { retorne f(x) }\naplique(função(n) { retorne n * n }, 7)",
			"49"},
		{"composição", `função componha(f, g) {
    retorne função(x) { retorne f(g(x)) }
}
função dobro(x) { retorne x * 2 }
função mais1(x) { retorne x + 1 }
componha(dobro, mais1)(4)`, "10"},
		{"cada volta do laço tem a sua variável", `var guardada = nulo
var i = 0
enquanto i < 3 {
    var valor = i * 10
    se i == 1 { guardada = função() { retorne valor } }
    i = i + 1
}
guardada()`, "10"},
		{"closure enxerga mudanças depois da criação", `var x = 1
var f = função() { retorne x }
x = 2
f()`, "2"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { expectValue(t, tt.input, tt.want) })
	}
}

func TestFunctionErrors(t *testing.T) {
	tests := []struct {
		name, input, want string
	}{
		{"argumentos demais", "função f(a) { }\nf(1, 2)", "2:1: a função f espera 1 argumento, mas recebeu 2"},
		{"argumentos de menos", "função f(a, b) { }\nf(1)", "2:1: a função f espera 2 argumentos, mas recebeu 1"},
		{"nenhum argumento esperado", "var g = função() { }\ng(1)", "2:1: a função g espera 0 argumentos, mas recebeu 1"},
		{"anônima", "função(x) { }()", "1:1: a função anônima espera 1 argumento, mas recebeu 0"},
		{"chamar um número", "var x = 5\nx()", "2:1: não é possível chamar inteiro (5): só funções podem ser chamadas"},
		{"chamar nulo", "nulo()", "1:1: não é possível chamar nulo"},
		{"chamar o resultado de uma conta", "(1 + 2)(3)", "1:4: não é possível chamar inteiro (3)"},
		{"função não declarada", "naoExiste(1)", "1:1: a variável 'naoExiste' não foi declarada"},
		{"chamada antes da declaração", "f()\nfunção f() { }", "1:1: a variável 'f' não foi declarada"},
		{"declaração repetida", "função f() { }\nfunção f() { }", "2:8: o nome 'f' já foi declarado neste bloco"},
		{"var e função com o mesmo nome", "var f = 1\nfunção f() { }", "2:8: o nome 'f' já foi declarado neste bloco"},
		{"parâmetro redeclarado no corpo", "função f(x) { var x = 2 }\nf(1)", "1:19: a variável 'x' já foi declarada neste bloco"},
		{"erro dentro da função", "função f(x) { retorne x + \"a\" }\nf(1)", `1:25: não é possível somar inteiro (1) e texto ("a")`},
		{"erro em um argumento", "função f(x) { }\nf(1 // 0)", "2:5: divisão por zero"},
		{"erro na expressão chamada", "x(1)", "1:1: a variável 'x' não foi declarada"},
		{"recursão infinita", "função f(n) { retorne f(n + 1) }\nf(0)",
			fmt.Sprintf("1:23: limite de %d chamadas aninhadas atingido", MaxCallDepth)},
		{"recursão mútua infinita", "função a() { retorne b() }\nfunção b() { retorne a() }\na()",
			"chamadas aninhadas atingido"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := run(t, tt.input)
			if err == nil {
				t.Fatalf("esperava o erro %q", tt.want)
			}
			re := err.(*RuntimeError)
			got := fmt.Sprintf("%d:%d: %s", re.Pos.Line, re.Pos.Column, re.Msg)
			if !strings.Contains(got, tt.want) {
				t.Errorf("\nesperava %s\nrecebeu  %s", tt.want, got)
			}
		})
	}
}

// Depois de um erro por excesso de chamadas, a profundidade volta a zero:
// o mesmo avaliador continua utilizável, como no REPL.
func TestDepthResetsAfterError(t *testing.T) {
	ev := New()
	if _, err := runWith(t, ev, "função f() { retorne f() }\nf()"); err == nil {
		t.Fatal("esperava o erro de limite de chamadas")
	}
	if ev.depth != 0 {
		t.Errorf("a profundidade deveria voltar a 0, ficou em %d", ev.depth)
	}
	if _, err := runWith(t, ev, "função g(n) { se n == 0 { retorne 0 }\n retorne g(n - 1) }\ng(100)"); err != nil {
		t.Errorf("o avaliador deveria continuar funcionando: %v", err)
	}
}

// BenchmarkFibonacci mede chamadas de função e aritmética. Rode com:
//
//	go test ./internal/evaluator -bench Fibonacci -benchmem
//
// Serve de referência para otimizações futuras, como uma VM de bytecode.
func BenchmarkFibonacci(b *testing.B) {
	program, errs := parser.Parse(`função fib(n) {
    se n < 2 { retorne n }
    retorne fib(n - 1) + fib(n - 2)
}
fib(20)`)
	if len(errs) > 0 {
		b.Fatal(errs)
	}
	for b.Loop() {
		if _, err := New().Eval(program, object.NewEnvironment()); err != nil {
			b.Fatal(err)
		}
	}
}

// Cada chamada em andamento entra no rastro do erro, da mais recente para a
// mais antiga, com o nome da função e a posição da chamada.
func TestTrace(t *testing.T) {
	src := "função a() { retorne 1 // 0 }\nvar b = função() { retorne a() }\nfunção c() { retorne b() }\nc()"
	_, err := run(t, src)
	re, ok := err.(*RuntimeError)
	if !ok {
		t.Fatalf("esperava *RuntimeError, recebeu %v", err)
	}
	want := []Frame{
		{Function: "a", Pos: token.Position{Line: 2, Column: 28}},
		{Function: "b", Pos: token.Position{Line: 3, Column: 22}},
		{Function: "c", Pos: token.Position{Line: 4, Column: 1}},
	}
	if len(re.Trace) != len(want) {
		t.Fatalf("rastro %v, esperava %v", re.Trace, want)
	}
	for i := range want {
		if re.Trace[i] != want[i] {
			t.Errorf("chamada %d: %v, esperava %v", i, re.Trace[i], want[i])
		}
	}

	// Fora de funções, o rastro fica vazio; erros nos argumentos também
	// não entram, porque acontecem antes da chamada
	for _, src := range []string{"1 // 0", "função f(x) { }\nf(1 // 0)"} {
		_, err := run(t, src)
		if re, ok := err.(*RuntimeError); !ok || len(re.Trace) != 0 {
			t.Errorf("%q: rastro %v", src, err)
		}
	}
}

// Uma anônima sem nome aparece como "função anônima" no rastro.
func TestTraceAnonymous(t *testing.T) {
	_, err := run(t, "[função() { retorne x }][0]()")
	re, ok := err.(*RuntimeError)
	if !ok || len(re.Trace) != 1 || re.Trace[0].Function != "função anônima" {
		t.Errorf("rastro: %v", err)
	}
}
