package lexer

import (
	"testing"
	"unicode/utf8"

	"github.com/DevMacielJr/caju/internal/fuzzseed"
	"github.com/DevMacielJr/caju/internal/token"
)

// FuzzLexer confere, para qualquer texto, que o lexer:
//   - termina: cada token consome pelo menos um caractere, menos o ';' do
//     fim do arquivo, então há no máximo um token por caractere, mais dois;
//   - nunca volta atrás: as posições só avançam;
//   - descreve todo erro: um token Illegal sempre traz a mensagem;
//   - continua devolvendo EOF depois do fim.
//
// Rode com: go test ./internal/lexer -fuzz FuzzLexer -fuzztime 1m
func FuzzLexer(f *testing.F) {
	fuzzseed.Add(func(src string) { f.Add(src) })
	f.Fuzz(func(t *testing.T, src string) {
		l := New(src)
		limit := utf8.RuneCountInString(src) + 2
		last := token.Position{Line: 1, Column: 1}
		for n := 0; ; n++ {
			if n > limit {
				t.Fatalf("mais de %d tokens para %d caracteres", limit, limit-2)
			}
			tok := l.NextToken()
			if tok.Pos.Line < last.Line || (tok.Pos.Line == last.Line && tok.Pos.Column < last.Column) {
				t.Fatalf("a posição voltou de %v para %v (%v)", last, tok.Pos, tok.Type)
			}
			last = tok.Pos
			if tok.Type == token.Illegal && tok.Literal == "" {
				t.Fatalf("token Illegal sem mensagem em %v", tok.Pos)
			}
			if tok.Type == token.EOF {
				break
			}
		}
		if tok := l.NextToken(); tok.Type != token.EOF {
			t.Fatalf("depois do EOF veio %v", tok.Type)
		}
	})
}
