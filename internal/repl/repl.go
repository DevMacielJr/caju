// Pacote repl implementa o modo interativo do Caju: lê uma entrada, executa
// e mostra o resultado, em laço (read-eval-print loop).
//
// Uma entrada pode ter várias linhas. Depois de cada linha, o REPL tenta
// analisar tudo o que foi digitado. Se o primeiro erro de sintaxe estiver
// no fim da entrada, como em "se x > 0 {" ou "1 +", falta texto, e não
// há erro de verdade: o REPL mostra "  ... " e espera a próxima linha.
// Se o erro estiver antes do fim, ele é mostrado na hora.
package repl

import (
	"bufio"
	"fmt"
	"io"
	"strings"

	"github.com/DevMacielJr/caju/internal/diag"
	"github.com/DevMacielJr/caju/internal/evaluator"
	"github.com/DevMacielJr/caju/internal/lexer"
	"github.com/DevMacielJr/caju/internal/object"
	"github.com/DevMacielJr/caju/internal/parser"
	"github.com/DevMacielJr/caju/internal/token"
)

const (
	prompt       = "caju> "
	continuation = "  ... "
)

const help = `Comandos:
  :ajuda    mostra esta ajuda
  :limpar   apaga as variáveis e funções criadas
  :sair     encerra (Ctrl+D, ou Ctrl+Z e Enter no Windows, também)

Um comando pode ocupar várias linhas: enquanto faltar um '}' ou o fim
de uma expressão, o REPL mostra "  ..." e espera a próxima linha. Duas
linhas em branco seguidas encerram a entrada, mesmo incompleta.
As linhas dos erros são contadas desde o início da sessão.
`

type repl struct {
	in     *bufio.Reader
	out    io.Writer
	ev     *evaluator.Evaluator
	env    *object.Environment
	source *diag.Source
}

// Run executa o REPL até o fim da entrada ou até o comando :sair. Tudo,
// inclusive os erros, vai para out, na ordem em que acontece.
func Run(in io.Reader, out io.Writer) {
	// A fonte começa vazia e cresce a cada entrada (veja eval)
	r := &repl{in: bufio.NewReader(in), out: out, source: &diag.Source{}}
	r.clear()
	r.loop()
}

// clear cria um avaliador e um ambiente novos, sem as variáveis antigas.
func (r *repl) clear() {
	r.ev = evaluator.New()
	r.ev.SetOutput(r.out)
	// O mesmo leitor das linhas digitadas, para que leia() e o REPL não
	// disputem os caracteres do terminal
	r.ev.SetInput(r.in)
	r.env = object.NewEnvironment()
}

func (r *repl) loop() {
	var entry strings.Builder
	blankLines := 0
	for {
		if entry.Len() == 0 {
			r.print(prompt)
		} else {
			r.print(continuation)
		}
		line, err := r.in.ReadString('\n')
		atEOF := err != nil
		if atEOF && line == "" {
			if entry.Len() > 0 {
				r.eval(entry.String(), true)
			}
			// Com Ctrl+D, o cursor fica depois do prompt; a quebra de linha
			// devolve o terminal limpo
			r.print("\n")
			return
		}
		line = strings.TrimRight(line, "\r\n")

		if entry.Len() == 0 {
			trimmed := strings.TrimSpace(line)
			if trimmed == "" {
				continue
			}
			if strings.HasPrefix(trimmed, ":") {
				if !r.command(trimmed) {
					return
				}
				continue
			}
		}

		entry.WriteString(line + "\n")
		if strings.TrimSpace(line) == "" {
			blankLines++
		} else {
			blankLines = 0
		}
		if r.eval(entry.String(), atEOF || blankLines >= 2) {
			entry.Reset()
			blankLines = 0
		}
		// A entrada acabou sem \n no fim: a resposta já fechou a linha
		if atEOF {
			return
		}
	}
}

// eval executa uma entrada. Devolve false se ela estiver incompleta e force
// for falso: nesse caso, o REPL espera mais linhas.
func (r *repl) eval(src string, force bool) bool {
	first := r.source.NextLine()
	program, errs := parser.ParseEntry(src, first)
	if len(errs) > 0 && !force && endsTooSoon(src, first, errs[0]) {
		return false
	}
	r.source.Append(src)
	if len(errs) > 0 {
		r.print(diag.Syntax(r.source, errs))
		return true
	}
	result, err := r.ev.Eval(program, r.env)
	if err != nil {
		r.print(diag.Runtime(r.source, err))
		return true
	}
	// Como no Python, nulo não aparece: escreva(...) já mostrou o que devia
	if result != object.NULL {
		r.print(object.Repr(result) + "\n")
	}
	return true
}

// endsTooSoon diz se o erro está no fim da entrada, ou seja, se o parser
// chegou ao fim do texto esperando mais.
func endsTooSoon(src string, firstLine int, err parser.Error) bool {
	l := lexer.NewAt(src, firstLine)
	tok := l.NextToken()
	for tok.Type != token.EOF {
		tok = l.NextToken()
	}
	return err.Pos == tok.Pos
}

// command executa um comando do REPL, como :ajuda. Devolve false para sair.
func (r *repl) command(cmd string) bool {
	switch cmd {
	case ":sair":
		return false
	case ":ajuda":
		r.print(help)
	case ":limpar":
		r.clear()
		r.print("Variáveis e funções apagadas.\n")
	default:
		r.print("Comando desconhecido: " + cmd + ". Digite :ajuda para ver os comandos.\n")
	}
	return true
}

// print escreve na saída. Um erro de escrita, como um terminal fechado, não
// tem para onde ser mostrado; o REPL termina quando a entrada acabar.
func (r *repl) print(s string) {
	_, _ = fmt.Fprint(r.out, s)
}
