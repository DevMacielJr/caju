// Pacote fuzzseed reúne as entradas iniciais dos testes de fuzzing: os
// exemplos, os programas de erro e trechos que exercitam cada parte da
// linguagem. O fuzzer parte delas e as modifica; começar de código válido
// ajuda a chegar mais rápido às partes profundas do parser e do avaliador.
package fuzzseed

import (
	"os"
	"path/filepath"
	"runtime"
)

// snippets são trechos curtos, escolhidos para cobrir a gramática.
var snippets = []string{
	"",
	"1 + 2 * 3 - 4 / 5 // 6 % 7",
	"var x = -1.5\nx = x * 2",
	`"olá\n\t\"mundo\"\\" + texto(1)`,
	"verdadeiro e não falso ou nulo == nulo",
	"1 < 2 == verdadeiro != (3 >= 4)",
	"se x { } senão se y { } senão { }",
	"se a {\n}\nsenão {\n}",
	"enquanto i < 10 { i = i + 1; se i == 5 { pare }; continue }",
	"para x em [1, 2, 3] { escreva(x) }",
	`para k em {"a": 1, "b": [2, {"c": 3}],} { }`,
	"função f(a, b) { retorne a + b }\nf(1, 2)",
	"var g = função(x) { retorne função(y) { retorne x + y } }\ng(1)(2)",
	"l[0][1] = d[\"x\"]",
	"({\"a\": 1})[\"a\"]",
	"(função() { retorne 1 })()",
	"# comentário\nnao funcao senao",
	"tamanho(\"ação\") + inteiro(\"42\") + decimal(\"1.5\")",
	"intervalo(0, 10, 3); chaves({}); contém([1], 1); remova([1], 0)",
	"9223372036854775807 + 1",
	"leia()",
	"x = = 1\n(1 2)\n[1,\n} ]",
	"\uFEFFvar ç = 1",
	"\"sem fim\n'aspas simples' ! & |",
}

// Add entrega cada semente a add, que é f.Add de um *testing.F.
func Add(add func(src string)) {
	for _, s := range snippets {
		add(s)
	}
	// Os arquivos ficam relativos a este pacote, e não a quem chama
	_, here, _, ok := runtime.Caller(0)
	if !ok {
		return
	}
	root := filepath.Join(filepath.Dir(here), "..", "..")
	for _, pattern := range []string{"examples/*.caju", "cmd/caju/testdata/erros/*.caju"} {
		files, _ := filepath.Glob(filepath.Join(root, pattern))
		for _, file := range files {
			if data, err := os.ReadFile(file); err == nil {
				add(string(data))
			}
		}
	}
}
