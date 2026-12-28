// Comando caju: por enquanto só mostra a versão.
// O REPL e a execução de arquivos chegam na etapa 8.
package main

import "fmt"

// version segue o versionamento semântico. Fica em 0.x enquanto a linguagem
// pode mudar sem aviso.
const version = "0.1.0"

func main() {
	fmt.Printf("Caju %s: interpretador em construção.\n", version)
}
