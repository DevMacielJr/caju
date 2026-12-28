// Pacote diag mostra os erros de sintaxe e de execução para quem escreveu o
// programa: a posição, a linha do código com um ^ embaixo da coluna, a
// mensagem e, em erros dentro de funções, o rastro das chamadas.
//
//	Erro de execução em fatorial.caju, linha 3, coluna 17:
//	  3 |     retorne n * x
//	    |                 ^
//	A variável 'x' não foi declarada.
//
//	Chamadas até o erro, da mais recente para a mais antiga:
//	  fatorial, chamada na linha 6, coluna 9
//
// Os pacotes parser e evaluator só produzem a posição e a mensagem; a
// apresentação fica aqui, separada, para que o terminal, o REPL e o
// playground mostrem os erros do mesmo jeito.
package diag

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/DevMacielJr/caju/internal/evaluator"
	"github.com/DevMacielJr/caju/internal/parser"
	"github.com/DevMacielJr/caju/internal/token"
)

// maxTraceLines limita o rastro. Uma recursão infinita tem 10.000 chamadas;
// mostrar todas esconderia a mensagem que importa.
const maxTraceLines = 10

// snippetWidth é quantos caracteres da linha do erro aparecem, no máximo.
// Uma linha mais longa, como a de um arquivo gerado por outro programa,
// aparece cortada em volta da coluna, com … nas pontas.
const snippetWidth = 80

// Source guarda o código-fonte dividido em linhas, para mostrar o trecho de
// cada erro.
type Source struct {
	// Name é o nome do arquivo, ou "" para código digitado no REPL ou no -e
	Name  string
	lines []string // lines[0] é a linha 1
}

// NewSource cria a fonte de um arquivo ou trecho de código.
func NewSource(name, text string) *Source {
	s := &Source{Name: name}
	s.Append(text)
	return s
}

// NextLine devolve o número da linha que o próximo Append vai ocupar. O
// REPL passa esse número a parser.ParseEntry antes de acrescentar a entrada.
func (s *Source) NextLine() int {
	return len(s.lines) + 1
}

// Append acrescenta um trecho, começando numa linha nova. É o que o REPL faz
// a cada entrada.
func (s *Source) Append(text string) {
	// O lexer também ignora o BOM; sem isso, a coluna 1 do arquivo ficaria
	// com um caractere invisível a mais
	text = strings.TrimPrefix(text, "\uFEFF")
	// Um "\n" no fim fecha a última linha, e não começa outra
	text = strings.TrimSuffix(text, "\n")
	s.lines = append(s.lines, strings.Split(text, "\n")...)
}

// Line devolve a linha n, sem o \r dos arquivos do Windows, ou "" se ela
// não existir.
func (s *Source) Line(n int) string {
	if n < 1 || n > len(s.lines) {
		return ""
	}
	return strings.TrimSuffix(s.lines[n-1], "\r")
}

// Syntax formata os erros de sintaxe, um depois do outro. Erros seguidos na
// mesma posição, como dois '}' que faltam no fim do arquivo, dividem um só
// trecho, com uma mensagem por linha.
func Syntax(src *Source, errs []parser.Error) string {
	var parts []string
	for i := 0; i < len(errs); {
		pos := src.locate(errs[i].Pos)
		msgs := []string{errs[i].Msg}
		i++
		for i < len(errs) && src.locate(errs[i].Pos) == pos {
			msgs = append(msgs, errs[i].Msg)
			i++
		}
		parts = append(parts, src.report("Erro de sintaxe", pos, msgs...))
	}
	return strings.Join(parts, "\n")
}

// Runtime formata um erro de execução. Um erro que não seja do avaliador,
// o que não deveria acontecer, aparece como veio.
func Runtime(src *Source, err error) string {
	var re *evaluator.RuntimeError
	if !errors.As(err, &re) {
		return "Erro de execução: " + err.Error() + "\n"
	}
	out := src.report("Erro de execução", re.Pos, re.Msg)
	if len(re.Trace) > 0 {
		out += "\nChamadas até o erro, da mais recente para a mais antiga:\n" + formatTrace(re.Trace)
	}
	return out
}

// report monta o cabeçalho, o trecho e a mensagem de um erro.
func (s *Source) report(kind string, pos token.Position, msgs ...string) string {
	pos = s.locate(pos)
	var b strings.Builder
	fmt.Fprintf(&b, "%s %s:\n", kind, s.where(pos))
	b.WriteString(s.snippet(pos))
	for _, msg := range msgs {
		b.WriteString(sentence(msg) + "\n")
	}
	return b.String()
}

// where diz onde está o erro: "em fatorial.caju, linha 3, coluna 5", ou só
// "na linha 3, coluna 5" quando não há arquivo.
func (s *Source) where(pos token.Position) string {
	if s.Name == "" {
		return "na " + pos.String()
	}
	return "em " + s.Name + ", " + pos.String()
}

// locate ajusta a posição dos erros no fim do arquivo. O fim do arquivo fica
// depois da última quebra de linha, numa linha vazia; apontar para ela não
// ajuda ninguém. Nesse caso, o erro passa para logo depois do último
// caractere escrito, que é onde falta o '}' ou o resto da expressão.
func (s *Source) locate(pos token.Position) token.Position {
	if !s.blankFrom(pos) {
		return pos
	}
	for n := min(pos.Line, len(s.lines)); n >= 1; n-- {
		if text := strings.TrimRight(s.Line(n), " \t"); text != "" {
			return token.Position{Line: n, Column: utf8.RuneCountInString(text) + 1}
		}
	}
	return pos
}

// blankFrom diz se do ponto pos até o fim do código só há espaços.
func (s *Source) blankFrom(pos token.Position) bool {
	if pos.Line <= len(s.lines) {
		rest := []rune(s.Line(pos.Line))
		if pos.Column-1 < len(rest) && strings.TrimSpace(string(rest[pos.Column-1:])) != "" {
			return false
		}
	}
	for n := pos.Line + 1; n <= len(s.lines); n++ {
		if strings.TrimSpace(s.Line(n)) != "" {
			return false
		}
	}
	return true
}

// snippet mostra a linha do erro com um ^ embaixo da coluna:
//
//	3 |     retorne n * x
//	  |                 ^
//
// As colunas contam caracteres, como no lexer. Uma tabulação antes da
// coluna é copiada para a linha do ^, para que os dois avancem igual no
// terminal. Caracteres largos, como emojis, ainda podem desalinhar o ^.
func (s *Source) snippet(pos token.Position) string {
	line, column := crop([]rune(s.Line(pos.Line)), pos.Column)
	num := strconv.Itoa(pos.Line)
	var pad strings.Builder
	col := 1
	for _, r := range line {
		if col >= column {
			break
		}
		if r == '\t' {
			pad.WriteByte('\t')
		} else {
			pad.WriteByte(' ')
		}
		col++
	}
	for ; col < column; col++ {
		pad.WriteByte(' ')
	}
	gutter := strings.Repeat(" ", len(num))
	return fmt.Sprintf("  %s | %s\n  %s | %s^\n", num, string(line), gutter, pad.String())
}

// crop corta uma linha longa em volta da coluna e devolve o trecho com a
// coluna correspondente dentro dele. O … conta como um caractere.
func crop(line []rune, column int) ([]rune, int) {
	if len(line) <= snippetWidth {
		return line, column
	}
	start := max(0, min(column-1-snippetWidth/2, len(line)-snippetWidth))
	end := min(len(line), start+snippetWidth)
	out := append([]rune(nil), line[start:end]...)
	column -= start
	if start > 0 {
		out = append([]rune{'…'}, out...)
		column++
	}
	if end < len(line) {
		out = append(out, '…')
	}
	return out, column
}

// formatTrace mostra as chamadas do rastro. Chamadas seguidas iguais, como
// as de uma recursão, viram uma linha só: "fatorial, chamada na linha 5,
// coluna 16 (repetida 9998 vezes)".
func formatTrace(frames []evaluator.Frame) string {
	type group struct {
		frame evaluator.Frame
		count int
	}
	var groups []group
	for _, f := range frames {
		if n := len(groups); n > 0 && groups[n-1].frame == f {
			groups[n-1].count++
			continue
		}
		groups = append(groups, group{frame: f, count: 1})
	}

	var b strings.Builder
	for i, g := range groups {
		if i == maxTraceLines {
			rest := 0
			for _, g := range groups[i:] {
				rest += g.count
			}
			fmt.Fprintf(&b, "  ... e mais %d %s\n", rest, plural(rest, "chamada", "chamadas"))
			break
		}
		fmt.Fprintf(&b, "  %s, chamada na %s", g.frame.Function, g.frame.Pos)
		if g.count > 1 {
			fmt.Fprintf(&b, " (repetida %d vezes)", g.count)
		}
		b.WriteByte('\n')
	}
	return b.String()
}

func plural(n int, singular, pluralForm string) string {
	if n == 1 {
		return singular
	}
	return pluralForm
}

// sentence transforma a mensagem em uma frase: maiúscula no início e ponto
// no fim. As mensagens dos pacotes começam com minúscula porque também
// aparecem no meio de outras frases, como em err.Error().
func sentence(msg string) string {
	r, size := utf8.DecodeRuneInString(msg)
	if r == utf8.RuneError {
		return msg
	}
	msg = string(unicode.ToUpper(r)) + msg[size:]
	if !strings.HasSuffix(msg, ".") && !strings.HasSuffix(msg, "!") && !strings.HasSuffix(msg, "?") {
		msg += "."
	}
	return msg
}
