package parser

import (
	"testing"

	"github.com/DevMacielJr/caju/internal/fuzzseed"
)

// FuzzParser confere, para qualquer texto, que o parser não entra em pânico
// e que cada erro tem posição e mensagem. Para os textos sem erro, confere
// a ida e volta: program.String() é código Caju válido, que analisado de
// novo dá a mesma árvore. É um teste forte, porque compara o parser com
// ele mesmo em milhões de entradas que ninguém escreveria à mão.
//
// Rode com: go test ./internal/parser -fuzz FuzzParser -fuzztime 1m
func FuzzParser(f *testing.F) {
	fuzzseed.Add(func(src string) { f.Add(src) })
	f.Fuzz(func(t *testing.T, src string) {
		program, errs := Parse(src)
		for _, e := range errs {
			if e.Pos.Line < 1 || e.Pos.Column < 1 || e.Msg == "" {
				t.Fatalf("erro sem posição ou mensagem: %#v", e)
			}
		}
		if len(errs) > maxErrors {
			t.Fatalf("%d erros, o máximo é %d", len(errs), maxErrors)
		}
		if len(errs) > 0 {
			return
		}

		printed := program.String()
		again, errs := Parse(printed)
		if len(errs) > 0 {
			t.Fatalf("o texto impresso não analisa de novo.\nimpresso:\n%s\nerros: %v", printed, errs)
		}
		if reprinted := again.String(); reprinted != printed {
			t.Fatalf("a ida e volta mudou a árvore.\nprimeira:\n%s\nsegunda:\n%s", printed, reprinted)
		}
	})
}
