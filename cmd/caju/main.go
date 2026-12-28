// Comando caju. Por enquanto, mostra a versão, executa um trecho de código
// com -e e mostra a árvore sintática com -ast. O REPL e a execução de
// arquivos chegam na etapa 8.
package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/DevMacielJr/caju/internal/ast"
	"github.com/DevMacielJr/caju/internal/evaluator"
	"github.com/DevMacielJr/caju/internal/object"
	"github.com/DevMacielJr/caju/internal/parser"
)

// version segue o versionamento semântico. Fica em 0.x enquanto a linguagem
// pode mudar sem aviso.
const version = "0.1.0"

func main() {
	// Mensagens de erro vão para a saída de erro, sem data e hora
	log.SetFlags(0)

	astSource := flag.String("ast", "", "mostra a árvore sintática do `código`, com parênteses")
	evalSource := flag.String("e", "", "executa o `código` e mostra o valor da última expressão")
	flag.Parse()

	switch {
	case *astSource != "":
		fmt.Println(parseOrExit(*astSource))
	case *evalSource != "":
		program := parseOrExit(*evalSource)
		result, err := evaluator.New().Eval(program, object.NewEnvironment())
		if err != nil {
			log.Println("Erro de execução na", err)
			os.Exit(1)
		}
		fmt.Println(object.Repr(result))
	default:
		fmt.Printf("Caju %s: interpretador em construção.\n", version)
	}
}

// parseOrExit analisa o código ou mostra os erros de sintaxe e encerra.
func parseOrExit(src string) *ast.Program {
	program, errs := parser.Parse(src)
	for _, err := range errs {
		log.Println("Erro de sintaxe na", err)
	}
	if len(errs) > 0 {
		os.Exit(1)
	}
	return program
}
