// Comando caju: executa arquivos .caju, trechos de código com -e, mostra a
// árvore sintática com -ast e, sem argumentos, abre o modo interativo.
package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"strings"

	"github.com/DevMacielJr/caju/internal/diag"
	"github.com/DevMacielJr/caju/internal/evaluator"
	"github.com/DevMacielJr/caju/internal/object"
	"github.com/DevMacielJr/caju/internal/parser"
	"github.com/DevMacielJr/caju/internal/repl"
)

// version segue o versionamento semântico. Fica em 0.x enquanto a linguagem
// pode mudar sem aviso.
const version = "0.2.0"

// Códigos de saída, para scripts e para a CI: 0 deu certo, 1 o programa
// Caju tem um erro, 2 o comando foi usado errado ou o arquivo não abriu.
const (
	exitOK    = 0
	exitError = 1
	exitUsage = 2
)

const usage = `Uso:
  caju                  abre o modo interativo (REPL)
  caju arquivo.caju     executa um arquivo
  caju -e "código"      executa o código e mostra o valor da última expressão
  caju -ast "código"    mostra a árvore sintática, com parênteses
  caju -versao          mostra a versão

`

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

// run é o programa inteiro, separado de main para que os testes o chamem
// com entradas e saídas em memória.
func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("caju", flag.ContinueOnError)
	// As mensagens do pacote flag são em inglês; as nossas vêm de usageError
	flags.SetOutput(io.Discard)
	astSource := flags.String("ast", "", "")
	evalSource := flags.String("e", "", "")
	showVersion := flags.Bool("versao", false, "")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			say(stdout, "%s", usage)
			return exitOK
		}
		return usageError(stderr, flagMessage(err))
	}
	set := map[string]bool{}
	flags.Visit(func(f *flag.Flag) { set[f.Name] = true })
	files := flags.Args()

	modes := len(set)
	if len(files) > 0 {
		modes++
	}
	switch {
	case modes > 1 || len(files) > 1:
		return usageError(stderr, "use uma opção de cada vez, e no máximo um arquivo")
	case *showVersion:
		say(stdout, "Caju %s\n", version)
		return exitOK
	case set["ast"]:
		return showAST(*astSource, stdout, stderr)
	case set["e"]:
		return execute(diag.NewSource("", *evalSource), *evalSource, stdin, stdout, stderr)
	case len(files) == 1:
		return runFile(files[0], stdin, stdout, stderr)
	default:
		say(stdout, "Caju %s. Digite :ajuda para ver os comandos, ou :sair para sair.\n", version)
		repl.Run(stdin, stdout)
		return exitOK
	}
}

func usageError(stderr io.Writer, msg string) int {
	say(stderr, "Erro: %s.\n\n%s", msg, usage)
	return exitUsage
}

// flagMessage traduz os erros mais comuns do pacote flag.
func flagMessage(err error) string {
	msg := err.Error()
	if name, ok := strings.CutPrefix(msg, "flag provided but not defined: "); ok {
		return "opção desconhecida: " + name
	}
	if name, ok := strings.CutPrefix(msg, "flag needs an argument: "); ok {
		return "a opção " + name + " precisa de um valor"
	}
	return msg
}

func showAST(src string, stdout, stderr io.Writer) int {
	program, errs := parser.Parse(src)
	if len(errs) > 0 {
		say(stderr, "%s", diag.Syntax(diag.NewSource("", src), errs))
		return exitError
	}
	say(stdout, "%v\n", program)
	return exitOK
}

func runFile(path string, stdin io.Reader, stdout, stderr io.Writer) int {
	info, err := os.Stat(path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		say(stderr, "Erro: o arquivo '%s' não existe.\n", path)
		return exitUsage
	case err != nil:
		say(stderr, "Erro: não foi possível abrir '%s': %v.\n", path, err)
		return exitUsage
	case info.IsDir():
		say(stderr, "Erro: '%s' é uma pasta, e não um arquivo.\n", path)
		return exitUsage
	}
	data, err := os.ReadFile(path)
	if err != nil {
		say(stderr, "Erro: não foi possível ler '%s': %v.\n", path, err)
		return exitUsage
	}
	src := string(data)
	return execute(diag.NewSource(path, src), src, stdin, stdout, stderr)
}

// execute analisa e executa um programa. A saída passa por um buffer: sem
// ele, cada escreva() seria uma chamada ao sistema operacional, e um laço
// que escreve muitas linhas ficaria várias vezes mais lento. leia() esvazia
// o buffer antes de esperar a resposta, para que a pergunta apareça.
func execute(source *diag.Source, src string, stdin io.Reader, stdout, stderr io.Writer) int {
	program, errs := parser.Parse(src)
	if len(errs) > 0 {
		say(stderr, "%s", diag.Syntax(source, errs))
		return exitError
	}

	out := bufio.NewWriter(stdout)
	ev := evaluator.New()
	ev.SetOutput(out)
	ev.SetInput(stdin)
	result, err := ev.Eval(program, object.NewEnvironment())
	// O que o programa escreveu antes do erro aparece antes da mensagem
	if flushErr := out.Flush(); flushErr != nil {
		say(stderr, "Erro: não foi possível escrever a saída: %v.\n", flushErr)
		return exitError
	}
	if err != nil {
		say(stderr, "%s", diag.Runtime(source, err))
		return exitError
	}
	// No -e, mostra o valor da última expressão, menos nulo. Em arquivos,
	// só o que o programa escrever com escreva()
	if source.Name == "" && result != object.NULL {
		say(stdout, "%v\n", object.Repr(result))
	}
	return exitOK
}

// say escreve na saída ou na saída de erros. Se nem isso der certo, como
// com um terminal fechado, não há onde avisar: o erro é descartado de
// propósito.
func say(w io.Writer, format string, args ...any) {
	_, _ = fmt.Fprintf(w, format, args...)
}
