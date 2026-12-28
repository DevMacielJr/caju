package evaluator

import (
	"bufio"
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/DevMacielJr/caju/internal/object"
	"github.com/DevMacielJr/caju/internal/parser"
)

func TestWrite(t *testing.T) {
	tests := []struct{ input, want string }{
		{`escreva("olá")`, "olá\n"},
		{`escreva()`, "\n"},
		// Textos sem aspas no nível de cima; dentro de coleções, com aspas
		{`escreva("a", 1, 2.0, verdadeiro, nulo)`, "a 1 2.0 verdadeiro nulo\n"},
		{`escreva(["a", 1], {"b": [2]})`, "[\"a\", 1] {\"b\": [2]}\n"},
		{`escreva(escreva)`, "<função nativa escreva>\n"},
		{"função f() { }\nescreva(f)", "<função f>\n"},
		{"para i em intervalo(3) { escreva(i) }", "0\n1\n2\n"},
	}
	for _, tt := range tests {
		var out bytes.Buffer
		ev := New()
		ev.SetOutput(&out)
		result, err := runWith(t, ev, tt.input)
		if err != nil {
			t.Fatalf("%q: %v", tt.input, err)
		}
		if out.String() != tt.want {
			t.Errorf("%q: escreveu %q, esperava %q", tt.input, out.String(), tt.want)
		}
		if tt.input == `escreva("olá")` && result != object.NULL {
			t.Errorf("escreva deveria devolver nulo, devolveu %s", object.Repr(result))
		}
	}
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errors.New("disco cheio") }

func TestWriteFailure(t *testing.T) {
	ev := New()
	ev.SetOutput(failingWriter{})
	for _, src := range []string{`escreva(1)`, `leia("nome: ")`} {
		_, err := runWith(t, ev, src)
		if err == nil || !strings.Contains(err.Error(), "não conseguiu escrever na saída: disco cheio") {
			t.Errorf("%s: erro inesperado %v", src, err)
		}
	}
}

func TestRead(t *testing.T) {
	var out bytes.Buffer
	ev := New()
	ev.SetOutput(&out)
	ev.SetInput(strings.NewReader("Maria\r\n42\núltima"))
	src := `var nome = leia("Nome: ")
var idade = inteiro(leia())
var resto = leia()
var fim = leia()
[nome, idade, resto, fim]`
	result, err := runWith(t, ev, src)
	if err != nil {
		t.Fatal(err)
	}
	// A última linha não tem \n; depois dela, a entrada acabou e vem nulo
	if got, want := object.Repr(result), `["Maria", 42, "última", nulo]`; got != want {
		t.Errorf("leia devolveu %s, esperava %s", got, want)
	}
	if out.String() != "Nome: " {
		t.Errorf("leia mostrou %q, esperava a mensagem sem quebra de linha", out.String())
	}
}

type failingReader struct{}

func (failingReader) Read([]byte) (int, error) { return 0, errors.New("teclado sumiu") }

func TestReadFailure(t *testing.T) {
	ev := New()
	ev.SetInput(failingReader{})
	_, err := runWith(t, ev, "leia()")
	if err == nil || !strings.Contains(err.Error(), "leia não conseguiu ler a entrada: teclado sumiu") {
		t.Errorf("erro inesperado %v", err)
	}
}

func TestBuiltins(t *testing.T) {
	tests := []struct{ input, want string }{
		{`tamanho("")`, "0"},
		{`tamanho("ação")`, "4"},
		{"tamanho([1, [2, 3]])", "2"},
		{`tamanho({"a": 1, "b": 2})`, "2"},

		{"tipo(1)", `"inteiro"`},
		{"tipo(1.0)", `"decimal"`},
		{`tipo("")`, `"texto"`},
		{"tipo(falso)", `"lógico"`},
		{"tipo(nulo)", `"nulo"`},
		{"tipo([])", `"lista"`},
		{"var d = {}\ntipo(d)", `"dicionário"`},
		{"tipo(função() { })", `"função"`},
		{"tipo(tipo)", `"função"`},

		{"texto(42)", `"42"`},
		{"texto(2.0)", `"2.0"`},
		{`texto("já é")`, `"já é"`},
		{"texto(nulo)", `"nulo"`},
		{`texto([1, "a"])`, `"[1, \"a\"]"`},
		{`"idade: " + texto(20)`, `"idade: 20"`},

		{`inteiro("42")`, "42"},
		{`inteiro(" -7 ")`, "-7"},
		{"inteiro(3)", "3"},
		{"inteiro(2.9)", "2"},
		{"inteiro(-2.9)", "-2"},
		{`decimal("2.5")`, "2.5"},
		{`decimal("-1e3")`, "-1000.0"},
		{`decimal("3")`, "3.0"},
		{"decimal(3)", "3.0"},
		{"decimal(0.5)", "0.5"},

		{"var l = [1]\nadicione(l, 2)\nadicione(l, [3])\nl", "[1, 2, [3]]"},
		{"var l = []\nadicione(l, 1)", "nulo"},
		{"var l = [1, 2, 3]\n[remova(l, 0), l]", "[1, [2, 3]]"},
		{"var l = [1, 2, 3]\n[remova(l, -1), l]", "[3, [1, 2]]"},
		{`var d = {"a": 1, "b": 2}` + "\n[remova(d, \"a\"), d]", `[1, {"b": 2}]`},

		{`var d = {"b": 1, "a": 2}` + "\nchaves(d)", `["b", "a"]`},
		{"var d = {}\nchaves(d)", "[]"},
		// chaves devolve uma lista nova: mudá-la não muda o dicionário
		{`var d = {"a": 1}` + "\nvar k = chaves(d)\nadicione(k, \"z\")\nd", `{"a": 1}`},

		{"intervalo(4)", "[0, 1, 2, 3]"},
		{"intervalo(0)", "[]"},
		{"intervalo(-3)", "[]"},
		{"intervalo(2, 5)", "[2, 3, 4]"},
		{"intervalo(5, 2)", "[]"},
		{"intervalo(0, 10, 3)", "[0, 3, 6, 9]"},
		{"intervalo(5, 0, -2)", "[5, 3, 1]"},
		{"intervalo(0, 5, -1)", "[]"},
		{"intervalo(9223372036854775806, 9223372036854775807)", "[9223372036854775806]"},
		{"intervalo(9223372036854775805, 9223372036854775807, 2)", "[9223372036854775805]"},
		{"tamanho(intervalo(-9223372036854775807 - 1, 9223372036854775807, 9223372036854775807))", "3"},
		{"intervalo(9223372036854775807, -9223372036854775807 - 1, -9223372036854775807 - 1)",
			"[9223372036854775807, -1]"},
		{"intervalo(10, 0, -3)", "[10, 7, 4, 1]"},

		{"contém([1, 2, [3]], [3])", "verdadeiro"},
		{"contém([1, 2], 2.0)", "verdadeiro"},
		{`contém([1, 2], "1")`, "falso"},
		{`var d = {"a": 1}` + "\n[contém(d, \"a\"), contém(d, \"b\"), contém(d, [1])]",
			"[verdadeiro, falso, falso]"},
		{`contém("caju", "aj")`, "verdadeiro"},
		{`contem("caju", "x")`, "falso"},

		// Um nome declarado esconde a função nativa, como acontece com blocos
		{"var tamanho = 3\ntamanho", "3"},
		{"função f() { var tipo = 1\nretorne tipo }\n[f(), tipo(1)]", `[1, "inteiro"]`},
		// Funções nativas são valores: podem ser guardadas e passadas
		{"var t = tamanho\nt([1, 2])", "2"},
		{"função aplique(f, x) { retorne f(x) }\naplique(tipo, 1)", `"inteiro"`},
		{"tamanho == tamanho", "verdadeiro"},
		{"contém == contem", "verdadeiro"},
	}
	for _, tt := range tests {
		expectValue(t, tt.input, tt.want)
	}
}

func TestBuiltinErrors(t *testing.T) {
	expectErrors(t, []errorCase{
		{"tamanho sem argumento", "tamanho()", "1:1: tamanho espera 1 argumento, mas recebeu 0"},
		{"tamanho de inteiro", "tamanho(5)",
			"1:1: tamanho vale para textos, listas e dicionários, mas recebeu inteiro (5)"},
		{"tipo com dois", "tipo(1, 2)", "1:1: tipo espera 1 argumento, mas recebeu 2"},
		{"texto sem argumento", "texto()", "1:1: texto espera 1 argumento"},
		{"leia com dois", "leia(1, 2)", "1:1: leia espera de 0 a 1 argumentos, mas recebeu 2"},

		{"inteiro de texto inválido", `inteiro("12a")`, `1:1: não é possível converter o texto "12a" em inteiro`},
		{"inteiro de decimal escrito", `inteiro("2.5")`, `1:1: não é possível converter o texto "2.5" em inteiro`},
		{"inteiro grande demais", `inteiro("99999999999999999999")`,
			`1:1: o número "99999999999999999999" é grande demais para um inteiro`},
		{"inteiro de decimal enorme", `inteiro(decimal("1e19"))`, "1:1: o decimal 1e+19 é grande demais para virar inteiro"},
		{"inteiro de decimal muito negativo", `inteiro(decimal("-1e19"))`, "1:1: o decimal -1e+19 é grande demais"},
		{"inteiro de lógico", "inteiro(verdadeiro)", "1:1: inteiro converte textos e decimais, mas recebeu lógico"},
		{"inteiro sem argumento", "inteiro()", "1:1: inteiro espera 1 argumento"},

		{"decimal de texto inválido", `decimal("abc")`, `1:1: não é possível converter o texto "abc" em decimal`},
		{"decimal de texto vazio", `decimal("  ")`, `1:1: não é possível converter o texto "  " em decimal`},
		{"decimal de inf", `decimal("inf")`, `1:1: não é possível converter o texto "inf" em decimal`},
		{"decimal de hexadecimal", `decimal("0x1p3")`, `1:1: não é possível converter o texto "0x1p3" em decimal`},
		{"decimal mal formado", `decimal("1..2")`, `1:1: não é possível converter o texto "1..2" em decimal`},
		{"decimal grande demais", `decimal("1e999")`, `1:1: o número "1e999" é grande demais para um decimal`},
		{"decimal de nulo", "decimal(nulo)", "1:1: decimal converte textos e inteiros, mas recebeu nulo"},
		{"decimal sem argumento", "decimal()", "1:1: decimal espera 1 argumento"},

		{"adicione em texto", `adicione("a", "b")`, `1:1: adicione espera uma lista`},
		{"adicione com um", "adicione([])", "1:1: adicione espera 2 argumentos, mas recebeu 1"},

		{"remova fora dos limites", "remova([1], 1)", "1:1: índice 1 fora dos limites"},
		{"remova de lista vazia", "remova([], 0)", "1:1: índice 0 fora dos limites: a coleção está vazia"},
		{"remova com índice texto", `remova([1], "0")`, "1:1: remova"},
		{"remova chave inexistente", "var d = {}\nremova(d, \"x\")", `2:1: a chave "x" não existe no dicionário`},
		{"remova chave decimal", "var d = {}\nremova(d, 1.5)", "2:1: decimal (1.5) não pode ser chave"},
		{"remova de texto", `remova("abc", 0)`, `1:1: remova vale para listas e dicionários, mas recebeu texto ("abc")`},
		{"remova com um", "remova([1])", "1:1: remova espera 2 argumentos"},

		{"chaves de lista", "chaves([1])", "1:1: chaves espera um dicionário, mas recebeu lista ([1])"},
		{"chaves sem argumento", "chaves()", "1:1: chaves espera 1 argumento"},

		{"intervalo sem argumento", "intervalo()", "1:1: intervalo espera de 1 a 3 argumentos, mas recebeu 0"},
		{"intervalo com quatro", "intervalo(1, 2, 3, 4)", "1:1: intervalo espera de 1 a 3 argumentos, mas recebeu 4"},
		{"intervalo decimal", "intervalo(1, 2.5)", "1:1: intervalo espera inteiros, mas o argumento 2 é decimal (2.5)"},
		{"intervalo passo zero", "intervalo(1, 5, 0)", "1:1: o passo do intervalo não pode ser zero"},
		{"intervalo grande demais", "intervalo(0, 9223372036854775807)",
			"1:1: o intervalo teria 9223372036854775807 elementos; o limite é 10000000"},
		{"intervalo inteiro grande demais", "intervalo(-9223372036854775807 - 1, 9223372036854775807)",
			"1:1: o intervalo teria 18446744073709551615 elementos"},
		{"intervalo negativo grande demais", "intervalo(9223372036854775807, -9223372036854775807 - 1, -1)",
			"1:1: o intervalo teria 18446744073709551615 elementos"},
		{"intervalo um a mais que o limite", "intervalo(10000001)", "1:1: o intervalo teria 10000001 elementos"},

		{"contém em inteiro", "contém(1, 1)", "1:1: contém vale para listas, dicionários e textos, mas recebeu inteiro (1)"},
		{"contém texto com inteiro", `contém("123", 1)`, "1:1: contém em um texto procura outro texto, mas recebeu inteiro (1)"},
		{"contém com um", "contém([1])", "1:1: contém espera 2 argumentos"},

		{"erro no argumento", "tamanho(x)", "1:9: a variável 'x' não foi declarada"},
		{"posição da chamada", "var l = [1]\nvar n = 1 + tamanho(5)", "2:13: tamanho vale para"},
	})
}

// Cada Evaluator tem as suas funções nativas, ligadas à sua própria saída:
// dois avaliadores não escrevem no lugar um do outro.
func TestBuiltinsBelongToTheirEvaluator(t *testing.T) {
	var out1, out2 bytes.Buffer
	ev1, ev2 := New(), New()
	ev1.SetOutput(&out1)
	ev2.SetOutput(&out2)
	program, _ := parser.Parse(`escreva("um")`)
	if _, err := ev1.Eval(program, object.NewEnvironment()); err != nil {
		t.Fatal(err)
	}
	if out1.String() != "um\n" || out2.String() != "" {
		t.Errorf("saídas: %q e %q", out1.String(), out2.String())
	}
}

// promptReader confere, a cada leitura, se a pergunta já chegou à saída.
type promptReader struct {
	out  *bytes.Buffer
	seen string
}

func (r *promptReader) Read(p []byte) (int, error) {
	r.seen = r.out.String()
	return copy(p, "resposta\n"), nil
}

// Com a saída num buffer, leia() esvazia o buffer antes de esperar a
// resposta: senão a pergunta só apareceria depois.
func TestReadFlushesOutput(t *testing.T) {
	var screen bytes.Buffer
	buffered := bufio.NewWriter(&screen)
	in := &promptReader{out: &screen}
	ev := New()
	ev.SetOutput(buffered)
	ev.SetInput(in)
	if _, err := runWith(t, ev, `escreva("antes")`+"\n"+`leia("Nome? ")`); err != nil {
		t.Fatal(err)
	}
	if in.seen != "antes\nNome? " {
		t.Errorf("na hora de ler, a tela tinha %q", in.seen)
	}

	ev.SetOutput(bufio.NewWriterSize(failingWriter{}, 16))
	if _, err := runWith(t, ev, `leia("x")`); err == nil ||
		!strings.Contains(err.Error(), "leia não conseguiu escrever na saída") {
		t.Errorf("erro inesperado %v", err)
	}
}

// SetInput usa um *bufio.Reader como ele é, sem outro buffer por cima: o
// REPL e leia() leem do mesmo lugar.
func TestSetInputSharesBufferedReader(t *testing.T) {
	shared := bufio.NewReader(strings.NewReader("um\ndois\n"))
	ev := New()
	ev.SetInput(shared)
	if _, err := runWith(t, ev, "leia()"); err != nil {
		t.Fatal(err)
	}
	if rest, _ := shared.ReadString('\n'); rest != "dois\n" {
		t.Errorf("depois de leia(), o leitor compartilhado tinha %q", rest)
	}
}
