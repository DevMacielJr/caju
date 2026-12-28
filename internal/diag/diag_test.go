package diag

import (
	"errors"
	"strings"
	"testing"

	"github.com/DevMacielJr/caju/internal/evaluator"
	"github.com/DevMacielJr/caju/internal/object"
	"github.com/DevMacielJr/caju/internal/parser"
	"github.com/DevMacielJr/caju/internal/token"
)

func pos(line, col int) token.Position { return token.Position{Line: line, Column: col} }

func TestSourceLines(t *testing.T) {
	s := NewSource("a.caju", "\uFEFFum\r\ndois\n\ntrês\n")
	want := []string{"um", "dois", "", "três"}
	for i, w := range want {
		if got := s.Line(i + 1); got != w {
			t.Errorf("Line(%d) = %q, esperava %q", i+1, got, w)
		}
	}
	if s.Line(0) != "" || s.Line(5) != "" {
		t.Error("linhas fora do texto deveriam ser vazias")
	}
	if s.NextLine() != 5 {
		t.Errorf("NextLine() = %d, esperava 5", s.NextLine())
	}
	// Append começa numa linha nova, como cada entrada do REPL
	s.Append("cinco")
	if s.Line(5) != "cinco" || s.NextLine() != 6 {
		t.Errorf("depois do Append: Line(5) = %q, NextLine() = %d", s.Line(5), s.NextLine())
	}
}

func TestSnippet(t *testing.T) {
	tests := []struct {
		name, src string
		pos       token.Position
		want      string
	}{
		{"coluna 1", "x + 1", pos(1, 1), "  1 | x + 1\n    | ^\n"},
		{"meio da linha", "var x = = 1", pos(1, 9), "  1 | var x = = 1\n    |         ^\n"},
		{"tabulações copiadas", "\t\tx", pos(1, 3), "  1 | \t\tx\n    | \t\t^\n"},
		{"caracteres acentuados contam um", "\"ação\" + x", pos(1, 10), "  1 | \"ação\" + x\n    |          ^\n"},
		{"depois do fim da linha", "abc", pos(1, 6), "  1 | abc\n    |      ^\n"},
		{"linha longa cortada no começo", strings.Repeat("a", 100) + "X" + strings.Repeat("b", 100), pos(1, 101),
			"  1 | …" + strings.Repeat("a", 40) + "X" + strings.Repeat("b", 39) + "…\n" +
				"    | " + strings.Repeat(" ", 41) + "^\n"},
		{"linha longa com erro no começo", "X" + strings.Repeat("b", 100), pos(1, 1),
			"  1 | X" + strings.Repeat("b", 79) + "…\n    | ^\n"},
		{"linha longa com erro no fim", strings.Repeat("a", 100) + "X", pos(1, 101),
			"  1 | …" + strings.Repeat("a", 79) + "X\n    | " + strings.Repeat(" ", 80) + "^\n"},
		{"linha longa, erro depois do fim", strings.Repeat("a", 100), pos(1, 101),
			"  1 | …" + strings.Repeat("a", 80) + "\n    | " + strings.Repeat(" ", 81) + "^\n"},
		{"linha com dois dígitos", strings.Repeat("\n", 11) + "x", pos(12, 1), "  12 | x\n     | ^\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := NewSource("", tt.src).snippet(tt.pos); got != tt.want {
				t.Errorf("\nesperava\n%s\nrecebeu\n%s", tt.want, got)
			}
		})
	}
}

func TestLocate(t *testing.T) {
	tests := []struct {
		name, src string
		pos, want token.Position
	}{
		{"erro no meio fica onde está", "a\nb", pos(1, 1), pos(1, 1)},
		{"fim do arquivo vai para o último caractere", "se x {\n\n\n", pos(4, 1), pos(1, 7)},
		{"espaços no fim da linha não contam", "se x {   \n", pos(2, 1), pos(1, 7)},
		{"fim na própria linha", "1 +", pos(1, 4), pos(1, 4)},
		{"depois do fim, com texto depois", "a\n\nb", pos(2, 1), pos(2, 1)},
		{"texto vazio", "", pos(1, 1), pos(1, 1)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := NewSource("", tt.src).locate(tt.pos); got != tt.want {
				t.Errorf("locate(%v) = %v, esperava %v", tt.pos, got, tt.want)
			}
		})
	}
}

func TestSentence(t *testing.T) {
	tests := map[string]string{
		"divisão por zero":       "Divisão por zero.",
		"índice fora":            "Índice fora.",
		"'para' percorre listas": "'para' percorre listas.",
		"já tem ponto.":          "Já tem ponto.",
		"pergunta?":              "Pergunta?",
		"":                       "",
	}
	for in, want := range tests {
		if got := sentence(in); got != want {
			t.Errorf("sentence(%q) = %q, esperava %q", in, got, want)
		}
	}
}

func TestSyntax(t *testing.T) {
	src := "var x = = 1\nse x = 2 {\n"
	_, errs := parser.Parse(src)
	got := Syntax(NewSource("", src), errs)
	want := "Erro de sintaxe na linha 1, coluna 9:\n" +
		"  1 | var x = = 1\n" +
		"    |         ^\n" +
		"Esperava uma expressão, encontrou '='.\n" +
		"\n" +
		"Erro de sintaxe na linha 2, coluna 6:\n"
	if !strings.HasPrefix(got, want) {
		t.Errorf("\nesperava o começo\n%s\nrecebeu\n%s", want, got)
	}
}

func TestRuntime(t *testing.T) {
	err := &evaluator.RuntimeError{
		Pos: pos(2, 5),
		Msg: "algo deu errado",
		Trace: []evaluator.Frame{
			{Function: "f", Pos: pos(3, 1)},
			{Function: "f", Pos: pos(3, 1)},
			{Function: "função anônima", Pos: pos(4, 2)},
		},
	}
	got := Runtime(NewSource("prog.caju", "a\n    erro\nf()\n g()"), err)
	want := "Erro de execução em prog.caju, linha 2, coluna 5:\n" +
		"  2 |     erro\n" +
		"    |     ^\n" +
		"Algo deu errado.\n" +
		"\n" +
		"Chamadas até o erro, da mais recente para a mais antiga:\n" +
		"  f, chamada na linha 3, coluna 1 (repetida 2 vezes)\n" +
		"  função anônima, chamada na linha 4, coluna 2\n"
	if got != want {
		t.Errorf("\nesperava\n%s\nrecebeu\n%s", want, got)
	}

	// Sem rastro, sem a seção de chamadas
	got = Runtime(NewSource("", "x"), &evaluator.RuntimeError{Pos: pos(1, 1), Msg: "erro"})
	if strings.Contains(got, "Chamadas") {
		t.Errorf("erro fora de funções mostrou o rastro:\n%s", got)
	}

	// Um erro que não seja do avaliador aparece como veio
	if got := Runtime(NewSource("", ""), errors.New("estranho")); got != "Erro de execução: estranho\n" {
		t.Errorf("erro comum: %q", got)
	}
}

func TestTraceIsLimited(t *testing.T) {
	var frames []evaluator.Frame
	for i := range 12 {
		frames = append(frames, evaluator.Frame{Function: "f", Pos: pos(i+1, 1)})
	}
	got := formatTrace(frames)
	lines := strings.Split(strings.TrimSuffix(got, "\n"), "\n")
	if len(lines) != maxTraceLines+1 || lines[maxTraceLines] != "  ... e mais 2 chamadas" {
		t.Errorf("rastro:\n%s", got)
	}

	got = formatTrace(frames[:maxTraceLines+1])
	if !strings.HasSuffix(got, "  ... e mais 1 chamada\n") {
		t.Errorf("rastro com uma chamada a mais:\n%s", got)
	}
}

// O rastro de um programa de verdade, da avaliação até a formatação.
func TestRuntimeFromEvaluator(t *testing.T) {
	src := "função f(n) {\n  se n == 0 { retorne 1 // 0 }\n  retorne f(n - 1)\n}\nf(3)"
	program, errs := parser.Parse(src)
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	_, err := evaluator.New().Eval(program, object.NewEnvironment())
	got := Runtime(NewSource("", src), err)
	want := "Chamadas até o erro, da mais recente para a mais antiga:\n" +
		"  f, chamada na linha 3, coluna 11 (repetida 3 vezes)\n" +
		"  f, chamada na linha 5, coluna 1\n"
	if !strings.HasSuffix(got, want) {
		t.Errorf("\nesperava o fim\n%s\nrecebeu\n%s", want, got)
	}
}
