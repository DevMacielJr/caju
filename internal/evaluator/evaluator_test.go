package evaluator

import (
	"fmt"
	"strings"
	"testing"

	"github.com/DevMacielJr/caju/internal/object"
	"github.com/DevMacielJr/caju/internal/parser"
)

// run analisa e executa o código em um avaliador e um ambiente novos.
func run(t *testing.T, src string) (object.Object, error) {
	t.Helper()
	return runWith(t, New(), src)
}

// runWith executa o código com um avaliador já existente.
func runWith(t *testing.T, ev *Evaluator, src string) (object.Object, error) {
	t.Helper()
	program, errs := parser.Parse(src)
	if len(errs) > 0 {
		t.Fatalf("%q: erros de sintaxe: %v", src, errs)
	}
	return ev.Eval(program, object.NewEnvironment())
}

// expectValue executa o código e compara o resultado, escrito como no código
// (object.Repr): textos entre aspas, decimais sempre com ponto.
func expectValue(t *testing.T, src, want string) {
	t.Helper()
	got, err := run(t, src)
	if err != nil {
		t.Fatalf("%q: erro inesperado: %v", src, err)
	}
	if repr := object.Repr(got); repr != want {
		t.Errorf("%q: esperava %s, recebeu %s (%s)", src, want, repr, got.Type())
	}
}

func TestArithmetic(t *testing.T) {
	tests := []struct{ input, want string }{
		{"5", "5"},
		{"-5", "-5"},
		{"--5", "5"},
		{"1 + 2 * 3", "7"},
		{"(1 + 2) * 3", "9"},
		{"10 - 4 - 3", "3"},
		{"2 * -3", "-6"},

		// / sempre dá decimal; // e % arredondam para baixo
		{"7 / 2", "3.5"},
		{"6 / 2", "3.0"},
		{"7 // 2", "3"},
		{"-7 // 2", "-4"},
		{"-7 % 2", "1"},
		{"7.5 // 2", "3.0"},
		{"7.5 % 2", "1.5"},

		// Inteiro com decimal vira decimal
		{"1 + 2.5", "3.5"},
		{"2.5 * 2", "5.0"},
		{"0.1 + 0.2", "0.30000000000000004"},
		{"-2.5", "-2.5"},
	}
	for _, tt := range tests {
		expectValue(t, tt.input, tt.want)
	}
}

func TestStrings(t *testing.T) {
	expectValue(t, `"Olá, " + "mundo"`, `"Olá, mundo"`)
	expectValue(t, `""  + ""`, `""`)
	expectValue(t, `"a" < "b"`, "verdadeiro")
	expectValue(t, `"B" < "a"`, "verdadeiro") // maiúsculas vêm antes na tabela Unicode
	expectValue(t, `"z" < "á"`, "verdadeiro")
	expectValue(t, `"abc" >= "abc"`, "verdadeiro")
}

func TestComparisonAndEquality(t *testing.T) {
	tests := []struct{ input, want string }{
		{"1 < 2", "verdadeiro"},
		{"2 <= 2", "verdadeiro"},
		{"3 > 4", "falso"},
		{"3 >= 4", "falso"},
		{"1.5 < 2", "verdadeiro"},
		{"1 == 1", "verdadeiro"},
		{"1 == 1.0", "verdadeiro"},
		{"1 != 2", "verdadeiro"},
		{`1 == "1"`, "falso"},
		{`"a" == "a"`, "verdadeiro"},
		{"verdadeiro == verdadeiro", "verdadeiro"},
		{"verdadeiro != falso", "verdadeiro"},
		{"nulo == nulo", "verdadeiro"},
		{"nulo == falso", "falso"},
		{"0 == falso", "falso"},
		// Acima de 2^53, dois inteiros diferentes podem virar o mesmo float64;
		// a comparação entre inteiros não passa por float64
		{"9007199254740993 == 9007199254740992", "falso"},
	}
	for _, tt := range tests {
		expectValue(t, tt.input, tt.want)
	}
}

func TestLogic(t *testing.T) {
	tests := []struct{ input, want string }{
		{"verdadeiro e falso", "falso"},
		{"verdadeiro e verdadeiro", "verdadeiro"},
		{"falso ou verdadeiro", "verdadeiro"},
		{"falso ou falso", "falso"},
		{"não verdadeiro", "falso"},
		{"nao falso", "verdadeiro"},
		{"não 1 == 2", "verdadeiro"},
		{"1 < 2 e 2 < 3", "verdadeiro"},
	}
	for _, tt := range tests {
		expectValue(t, tt.input, tt.want)
	}
}

// Com curto-circuito, o lado direito nem é avaliado quando o esquerdo já
// decide o resultado. Aqui, o lado direito daria erro se fosse avaliado.
func TestShortCircuit(t *testing.T) {
	expectValue(t, "falso e naoExiste", "falso")
	expectValue(t, "verdadeiro ou 1 // 0 == 0", "verdadeiro")
	expectValue(t, "falso e 1", "falso")
}

func TestVariablesAndScopes(t *testing.T) {
	tests := []struct {
		name, input, want string
	}{
		{"declaração", "var x = 5\nx", "5"},
		{"atribuição", "var x = 5\nx = x * 2\nx", "10"},
		{"várias variáveis", "var a = 1\nvar b = a + 1\na + b", "3"},
		{"bloco enxerga o de fora", "var x = 1\n{ x = x + 1 }\nx", "2"},
		{"variável do bloco some no fim", "var x = 1\n{ var x = 99 }\nx", "1"},
		{"bloco esconde o de fora", "var x = 1\nvar y = 0\n{ var x = 10\n y = x }\ny", "10"},
		{"acentos e sinônimos", "var ação = 3\nação", "3"},
		{"comando que não é expressão dá nulo", "var x = 1", "nulo"},
		{"programa vazio", "", "nulo"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { expectValue(t, tt.input, tt.want) })
	}
}

func TestIfAndWhile(t *testing.T) {
	tests := []struct {
		name, input, want string
	}{
		{"se verdadeiro", "var r = 0\nse 1 < 2 { r = 1 }\nr", "1"},
		{"se falso", "var r = 0\nse 1 > 2 { r = 1 }\nr", "0"},
		{"senão", "var r = 0\nse falso { r = 1 } senão { r = 2 }\nr", "2"},
		{"senão se", `var n = 0
var r = ""
se n > 0 {
    r = "positivo"
}
senão se n < 0 {
    r = "negativo"
}
senão {
    r = "zero"
}
r`, `"zero"`},
		{"enquanto", "var i = 0\nvar soma = 0\nenquanto i < 5 {\n i = i + 1\n soma = soma + i\n}\nsoma", "15"},
		{"enquanto que não executa", "var i = 10\nenquanto i < 5 { i = i + 1 }\ni", "10"},
		{"pare", "var i = 0\nenquanto verdadeiro {\n i = i + 1\n se i == 3 { pare }\n}\ni", "3"},
		{"continue", `var i = 0
var pares = 0
enquanto i < 10 {
    i = i + 1
    se i % 2 == 1 { continue }
    pares = pares + 1
}
pares`, "5"},
		{"pare só sai do laço de dentro", `var externos = 0
var i = 0
enquanto i < 3 {
    i = i + 1
    var j = 0
    enquanto verdadeiro {
        j = j + 1
        se j == 2 { pare }
    }
    externos = externos + j
}
externos`, "6"},
		{"variável do corpo é nova a cada volta", `var i = 0
var total = 0
enquanto i < 3 {
    var dentro = 1
    total = total + dentro
    i = i + 1
}
total`, "3"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { expectValue(t, tt.input, tt.want) })
	}
}

func TestRuntimeErrors(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string // "linha:coluna: início da mensagem"
	}{
		{"variável não declarada", "x + 1", "1:1: a variável 'x' não foi declarada"},
		{"atribuição sem var", "x = 1",
			"1:1: a variável 'x' não foi declarada. Para criá-la, use var x = ..."},
		{"declaração repetida", "var x = 1\nvar x = 2",
			"2:5: a variável 'x' já foi declarada neste bloco. Para mudar o valor, use x = ..."},
		{"variável do bloco não existe fora", "{ var y = 1 }\ny", "2:1: a variável 'y' não foi declarada"},
		{"texto mais inteiro", `"idade: " + 20`,
			`1:11: não é possível somar texto ("idade: ") e inteiro (20)`},
		{"subtrair textos", `"a" - "b"`, `1:5: não é possível subtrair texto ("a") e texto ("b")`},
		{"lógico mais inteiro", "verdadeiro + 1",
			"1:12: não é possível somar lógico (verdadeiro) e inteiro (1)"},
		{"nulo em conta", "nulo * 2", "1:6: não é possível multiplicar nulo e inteiro (2)"},
		{"comparar tipos diferentes", `1 < "2"`,
			`1:3: não é possível comparar inteiro (1) e texto ("2") com '<'`},
		{"divisão por zero", "1 / 0", "1:3: divisão por zero"},
		{"divisão decimal por zero", "1.5 / 0.0", "1:5: divisão por zero"},
		{"divisão inteira por zero", "1 // 0", "1:3: divisão por zero"},
		{"resto por zero", "5 % 0", "1:3: divisão por zero"},
		{"estouro na soma", "9223372036854775807 + 1",
			"1:21: o resultado passa do limite dos inteiros"},
		{"estouro no menos unário", "var m = -9223372036854775807 - 1\n-m",
			"2:1: o resultado passa do limite dos inteiros"},
		{"estouro decimal", "var x = 1.5\nvar i = 0\nenquanto i < 2000 {\n x = x * x\n i = i + 1\n}",
			"4:8: o resultado passa do limite dos decimais"},
		{"menos em texto", `-"a"`, `1:1: o '-' só se aplica a números, mas o valor é texto ("a")`},
		{"não em número", "não 1", "1:1: 'não' espera um valor lógico, mas o valor é inteiro (1)"},
		{"e com número à esquerda", "1 e verdadeiro",
			"1:3: 'e' espera valores lógicos, mas o lado esquerdo é inteiro (1)"},
		{"ou com número à direita", "falso ou 0",
			"1:7: 'ou' espera valores lógicos, mas o lado direito é inteiro (0)"},
		{"condição do se não lógica", "se 1 { }",
			"1:4: a condição do 'se' deve ser um valor lógico (verdadeiro ou falso), mas é inteiro (1)"},
		{"condição do enquanto não lógica", `enquanto "sim" { }`,
			`1:10: a condição do 'enquanto' deve ser um valor lógico (verdadeiro ou falso), mas é texto ("sim")`},
		{"texto longo na mensagem vira só o tipo", `"um texto bem comprido aqui" * 2`,
			"1:30: não é possível multiplicar texto e inteiro (2)"},
		{"erro dentro do laço para a execução", "var i = 0\nenquanto verdadeiro {\n i = i + \"1\"\n}",
			`3:8: não é possível somar inteiro (0) e texto ("1")`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := run(t, tt.input)
			if err == nil {
				t.Fatalf("esperava o erro %q", tt.want)
			}
			re, ok := err.(*RuntimeError)
			if !ok {
				t.Fatalf("esperava *RuntimeError, recebeu %T", err)
			}
			got := fmt.Sprintf("%d:%d: %s", re.Pos.Line, re.Pos.Column, re.Msg)
			if !strings.HasPrefix(got, tt.want) {
				t.Errorf("\nesperava %s\nrecebeu  %s", tt.want, got)
			}
		})
	}
}

// Os recursos que o parser já entende, mas o avaliador ainda não executa,
// dão um erro claro em vez de um pânico.
func TestNotYetImplemented(t *testing.T) {
	inputs := []string{
		"[1, 2]",
		`"abc"[0]`,
		"var d = {}",
		"para x em y { }",
		"var l = 1\nl[0] = 1",
	}
	for _, src := range inputs {
		_, err := run(t, src)
		if err == nil || !strings.Contains(err.Error(), "ainda não está disponível") {
			t.Errorf("%q: esperava o erro de recurso indisponível, recebeu %v", src, err)
		}
	}
}

// O ambiente sobrevive entre execuções, como vai acontecer no REPL: uma
// linha declara a variável, e a seguinte a usa.
func TestEnvironmentPersists(t *testing.T) {
	env := object.NewEnvironment()
	ev := New()
	for _, src := range []string{"var x = 2", "x = x * 21"} {
		program, _ := parser.Parse(src)
		if _, err := ev.Eval(program, env); err != nil {
			t.Fatal(err)
		}
	}
	if x, _ := env.Get("x"); object.Repr(x) != "42" {
		t.Errorf("esperava x = 42, recebeu %v", x)
	}
}

func TestRuntimeErrorString(t *testing.T) {
	_, err := run(t, "\n  y")
	if got, want := err.Error(), "linha 2, coluna 3: a variável 'y' não foi declarada"; got != want {
		t.Errorf("esperava %q, recebeu %q", want, got)
	}
}

func TestMoreOperators(t *testing.T) {
	tests := []struct{ input, want string }{
		{"5.5 - 0.5", "5.0"},
		{"2.0 <= 2", "verdadeiro"},
		{"3.0 > 2", "verdadeiro"},
		{"3.0 >= 4", "falso"},
		{"-7.5 // 2", "-4.0"},
		{`"abc" <= "abd"`, "verdadeiro"},
		{`"b" > "a"`, "verdadeiro"},
		{`"a" != "b"`, "verdadeiro"},
		{"falso == falso", "verdadeiro"},
	}
	for _, tt := range tests {
		expectValue(t, tt.input, tt.want)
	}
}

// Um erro dentro de uma subexpressão (condição, operando, lado de uma
// operação) interrompe a avaliação e chega intacto ao topo.
func TestErrorsInsideSubexpressions(t *testing.T) {
	inputs := []string{
		"se x { }",
		"enquanto x { }",
		"-x",
		"não x",
		"x e verdadeiro",
		"verdadeiro e x",
		"x + 1",
		"1 + x",
		"var y = x",
		"var y = 1\ny = x",
		"{ x }",
		"se falso { } senão { x }",
		"se falso { } senão se x { }",
		"var i = 0\nenquanto i < 1 { i = i + 1\n x }",
		"7.5 // 0",
	}
	for _, src := range inputs {
		if _, err := run(t, src); err == nil {
			t.Errorf("%q: esperava um erro", src)
		}
	}
}
