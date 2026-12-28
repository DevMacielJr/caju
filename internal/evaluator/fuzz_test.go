package evaluator

import (
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/DevMacielJr/caju/internal/fuzzseed"
	"github.com/DevMacielJr/caju/internal/object"
	"github.com/DevMacielJr/caju/internal/parser"
)

// fuzzLimits são pequenos para que cada execução termine rápido: o fuzzer
// encontra laços infinitos e textos que dobram de tamanho em segundos.
var fuzzLimits = Limits{MaxSteps: 2000, MaxTextSize: 10_000, MaxRangeSize: 1000}

// FuzzEval executa qualquer programa que analise sem erros e confere que o
// avaliador não entra em pânico, que todo erro é um *RuntimeError com
// posição e mensagem, e que todo resultado pode ser mostrado.
//
// Rode com: go test ./internal/evaluator -fuzz FuzzEval -fuzztime 1m
func FuzzEval(f *testing.F) {
	fuzzseed.Add(func(src string) { f.Add(src) })
	f.Fuzz(func(t *testing.T, src string) {
		program, errs := parser.Parse(src)
		if len(errs) > 0 {
			return
		}
		ev := New()
		ev.SetOutput(io.Discard)
		ev.SetInput(strings.NewReader("1\nabc\n"))
		ev.SetLimits(fuzzLimits)
		result, err := ev.Eval(program, object.NewEnvironment())
		if err != nil {
			var re *RuntimeError
			if !errors.As(err, &re) {
				t.Fatalf("erro que não é *RuntimeError: %T %v", err, err)
			}
			if re.Pos.Line < 1 || re.Pos.Column < 1 || re.Msg == "" {
				t.Fatalf("erro sem posição ou mensagem: %#v", re)
			}
			if ev.depth != 0 {
				t.Fatalf("a profundidade ficou em %d depois do erro", ev.depth)
			}
			return
		}
		_ = object.Repr(result)
	})
}
