package repl

import (
	"bytes"
	"strings"
	"testing"
)

// session roda o REPL com as linhas dadas e devolve tudo o que ele
// escreveu. Num terminal, cada linha digitada aparece depois do prompt; aqui
// a entrada não é ecoada, então os prompts aparecem seguidos.
func session(input string) string {
	var out bytes.Buffer
	Run(strings.NewReader(input), &out)
	return out.String()
}

func TestValues(t *testing.T) {
	tests := []struct{ name, input, want string }{
		{"expressão", "1 + 2\n", "caju> 3\ncaju> \n"},
		{"texto entre aspas", "\"a\" + \"b\"\n", "caju> \"ab\"\ncaju> \n"},
		{"nulo não aparece", "nulo\n", "caju> caju> \n"},
		{"declaração não mostra nada", "var x = 1\n", "caju> caju> \n"},
		{"variáveis continuam", "var x = 20\nx + 1\n", "caju> caju> 21\ncaju> \n"},
		{"escreva", "escreva(\"oi\")\n", "caju> oi\ncaju> \n"},
		{"linhas em branco são ignoradas", "\n  \n2\n", "caju> caju> caju> 2\ncaju> \n"},
		{"sem \\n no fim", "5", "caju> 5\n"},
		{"fim do arquivo do Windows", "5\r\n", "caju> 5\ncaju> \n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := session(tt.input); got != tt.want {
				t.Errorf("\nesperava %q\nrecebeu  %q", tt.want, got)
			}
		})
	}
}

func TestMultiLine(t *testing.T) {
	tests := []struct{ name, input, want string }{
		{"bloco", "se verdadeiro {\nescreva(1)\n}\n", "caju>   ...   ... 1\ncaju> \n"},
		{"função", "função f(x) {\nretorne x * 2\n}\nf(4)\n", "caju>   ...   ... caju> 8\ncaju> \n"},
		{"expressão incompleta", "1 +\n2\n", "caju>   ... 3\ncaju> \n"},
		{"lista em várias linhas", "[1,\n2]\n", "caju>   ... [1, 2]\ncaju> \n"},
		{"dicionário em várias linhas", "var d = {\n\"a\": 1,\n}\nd\n",
			"caju>   ...   ... caju> {\"a\": 1}\ncaju> \n"},
		{"uma linha em branco no meio", "se verdadeiro {\n\nescreva(1)\n}\n", "caju>   ...   ...   ... 1\ncaju> \n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := session(tt.input); got != tt.want {
				t.Errorf("\nesperava %q\nrecebeu  %q", tt.want, got)
			}
		})
	}
}

func TestErrors(t *testing.T) {
	// Um erro de verdade aparece na hora, sem esperar mais linhas
	got := session("var x = = 1\nx\n")
	want := "caju> Erro de sintaxe na linha 1, coluna 9:\n" +
		"  1 | var x = = 1\n" +
		"    |         ^\n" +
		"Esperava uma expressão, encontrou '='.\n" +
		"caju> Erro de execução na linha 2, coluna 1:\n"
	if !strings.HasPrefix(got, want) {
		t.Errorf("\nesperava o começo\n%s\nrecebeu\n%s", want, got)
	}

	// Duas linhas em branco encerram uma entrada incompleta e mostram o erro
	got = session("se verdadeiro {\n\n\n1\n")
	if !strings.Contains(got, "Esperava '}' para fechar o '{'") || !strings.HasSuffix(got, "caju> 1\ncaju> \n") {
		t.Errorf("entrada abandonada:\n%s", got)
	}

	// O fim da entrada também encerra uma entrada incompleta
	got = session("se verdadeiro {\n")
	if !strings.Contains(got, "Esperava '}' para fechar o '{' da linha 1, coluna 15, encontrou o fim da entrada.") {
		t.Errorf("fim no meio de um bloco:\n%s", got)
	}

	// Depois de um erro, as variáveis continuam
	got = session("var x = 1\nx // 0\nx\n")
	if !strings.Contains(got, "Divisão por zero.\ncaju> 1\n") {
		t.Errorf("depois do erro:\n%s", got)
	}
}

// Um erro numa função digitada antes aponta para a linha certa da sessão,
// com o texto daquela linha.
func TestErrorInsideEarlierEntry(t *testing.T) {
	got := session("função f() {\n  retorne y\n}\n1\nf()\n")
	want := "Erro de execução na linha 2, coluna 11:\n" +
		"  2 |   retorne y\n" +
		"    |           ^\n" +
		"A variável 'y' não foi declarada.\n" +
		"\n" +
		"Chamadas até o erro, da mais recente para a mais antiga:\n" +
		"  f, chamada na linha 5, coluna 1\n"
	if !strings.Contains(got, want) {
		t.Errorf("\nesperava\n%s\nrecebeu\n%s", want, got)
	}
}

func TestCommands(t *testing.T) {
	got := session(":ajuda\n")
	if !strings.Contains(got, ":limpar") || !strings.Contains(got, ":sair") {
		t.Errorf(":ajuda:\n%s", got)
	}

	if got := session(":sair\n1\n"); got != "caju> " {
		t.Errorf(":sair deveria encerrar sem executar o resto: %q", got)
	}

	got = session("var x = 1\n:limpar\nx\n")
	if !strings.Contains(got, "Variáveis e funções apagadas.\n") ||
		!strings.Contains(got, "A variável 'x' não foi declarada") {
		t.Errorf(":limpar:\n%s", got)
	}

	got = session("  :xyz  \n")
	if !strings.Contains(got, "Comando desconhecido: :xyz. Digite :ajuda") {
		t.Errorf("comando desconhecido:\n%s", got)
	}
}

// leia() lê do mesmo leitor que o REPL: a linha seguinte é a resposta, e
// não um comando.
func TestRead(t *testing.T) {
	got := session("var nome = leia(\"Nome? \")\nMaria\nnome\n")
	if got != "caju> Nome? caju> \"Maria\"\ncaju> \n" {
		t.Errorf("leia no REPL: %q", got)
	}
}
