// Comando caju. Por enquanto, mostra a versão e, com -ast, a árvore
// sintática de um trecho de código. O REPL e a execução de arquivos chegam
// na etapa 8.
package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/DevMacielJr/caju/internal/parser"
)

// version segue o versionamento semântico. Fica em 0.x enquanto a linguagem
// pode mudar sem aviso.
const version = "0.1.0"

func main() {
	// Mensagens de erro vão para a saída de erro, sem data e hora
	log.SetFlags(0)

	astSource := flag.String("ast", "", "mostra a árvore sintática do `código`, com parênteses")
	flag.Parse()

	if *astSource == "" {
		fmt.Printf("Caju %s: interpretador em construção.\n", version)
		return
	}

	program, errs := parser.Parse(*astSource)
	for _, err := range errs {
		log.Println("Erro de sintaxe na", err)
	}
	if len(errs) > 0 {
		os.Exit(1)
	}
	fmt.Println(program)
}
