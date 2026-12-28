package diag

import (
	"io"
	"strings"
	"testing"

	"github.com/DevMacielJr/caju/internal/evaluator"
	"github.com/DevMacielJr/caju/internal/fuzzseed"
	"github.com/DevMacielJr/caju/internal/object"
	"github.com/DevMacielJr/caju/internal/parser"
)

// FuzzReport passa qualquer texto pelo caminho inteiro, da análise até a
// mensagem formatada, como o comando caju faz. Confere que a formatação não
// entra em pânico com posições estranhas (fim do arquivo, linhas vazias,
// tabulações, caracteres de vários bytes) e que todo relatório tem o
// trecho com o ^.
//
// Rode com: go test ./internal/diag -fuzz FuzzReport -fuzztime 1m
func FuzzReport(f *testing.F) {
	fuzzseed.Add(func(src string) { f.Add(src) })
	f.Fuzz(func(t *testing.T, src string) {
		source := NewSource("fuzz.caju", src)
		program, errs := parser.Parse(src)
		var report string
		if len(errs) > 0 {
			report = Syntax(source, errs)
		} else {
			ev := evaluator.New()
			ev.SetOutput(io.Discard)
			ev.SetInput(strings.NewReader(""))
			ev.SetLimits(evaluator.Limits{MaxSteps: 2000, MaxTextSize: 10_000, MaxRangeSize: 1000})
			_, err := ev.Eval(program, object.NewEnvironment())
			if err == nil {
				return
			}
			report = Runtime(source, err)
		}
		if !strings.Contains(report, "^\n") {
			t.Fatalf("relatório sem o ^:\n%s", report)
		}
	})
}
