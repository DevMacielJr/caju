# Caju

Caju é uma linguagem de programação pequena, com palavras-chave em português, e um interpretador escrito em Go do zero, sem geradores de parser. O nome homenageia o caju, símbolo do Rio Grande do Norte.

> 🚧 **Em construção.** O lexer e o parser estão prontos: o código já vira uma árvore sintática. A linguagem ainda não executa programas. Veja o [roteiro](#roteiro).

## Como a linguagem vai ser

```
função fatorial(n) {
    se n <= 1 {
        retorne 1
    }
    retorne n * fatorial(n - 1)
}

escreva(fatorial(10))
```

## Como rodar

**Pré-requisito:** Go 1.21 ou mais recente. O `go.mod` pede o Go 1.27.5 (diretiva `toolchain`). Se a sua versão for mais antiga, o próprio comando `go` baixa a 1.27.5 na primeira execução, desde que `GOTOOLCHAIN` esteja com o valor padrão, `auto`.

```bash
go run ./cmd/caju        # mostra a versão
go run ./cmd/caju -ast "1 + 2 * 3 == 7 e não falso"   # mostra a árvore sintática
go test ./...            # roda os testes
go vet ./...             # procura erros comuns
```

## Integração contínua

A cada push na `main` e a cada pull request, o GitHub Actions confere se o `go.mod` está organizado e roda o `go vet`, os testes com o detector de condições de corrida (`-race`) e o golangci-lint. O `-race` precisa de cgo e de um compilador C, por isso só roda na CI.

## Decisões técnicas

### Lexer

- **Escrito à mão, rune por rune:** o código é UTF-8, então o lexer lê caracteres (runes) e não bytes. Nomes podem ter acentos, como `ação`, e a coluna das mensagens de erro conta caracteres, como no editor.
- **Fim de linha encerra o comando:** não é preciso escrever `;`. Como no Go, o lexer insere um `;` quando a linha termina em algo que pode encerrar um comando: um nome, um valor, `retorne`, `pare`, `continue`, `)`, `]` ou `}`. Uma linha que termina em `+` continua na seguinte.
- **Quebras de linha livres dentro de `(` e `[`:** como em Python, uma chamada ou uma lista pode ocupar várias linhas. O lexer guarda uma pilha de parênteses, colchetes e chaves abertos. Dentro de `{`, as quebras de linha voltam a encerrar comandos, então uma função escrita dentro de uma chamada funciona.
- **`senão` na mesma linha do `}` ou na seguinte:** pela regra acima, um `}` no fim da linha encerra o comando. Por isso, o Go exige `} else {` na mesma linha. O Caju aceita os dois estilos: o parser ignora o `;` de fim de linha quando o próximo token é `senão`.
- **Erros como tokens:** um erro léxico vira um token `Illegal` com a mensagem e a posição, e a leitura continua. Assim, o parser pode relatar vários erros de uma vez.
- **Mensagens com dica:** `!`, `&&` e aspas simples recebem uma sugestão, como "Para negar, use 'não'".
- **Sinônimos sem acento:** `funcao`, `senao` e `nao` valem como `função`, `senão` e `não`.
- **Números:** `3.14` é decimal, mas `3.` não é aceito. O sinal de `-7` é um operador, e o parser monta o número negativo. `12abc` é um erro, e não o número 12 seguido do nome `abc`.

### Parser

- **Pratt parser nas expressões:** cada token tem uma função para quando começa uma expressão (como `-x`) e outra para quando aparece depois de um valor (como `a + b`). A precedência fica numa tabela, e não em uma função de gramática para cada nível, como na descida recursiva clássica. O núcleo é `parseExpression`, em [`internal/parser/parser.go`](internal/parser/parser.go).
- **Precedência**, da mais fraca para a mais forte: `ou`, `e`, `não`, `==` `!=`, `<` `<=` `>` `>=`, `+` `-`, `*` `/` `//` `%` e o `-` unário. Operadores do mesmo nível associam à esquerda: `1 - 2 - 3` é `(1 - 2) - 3`.
- **`não` abaixo das comparações**, como em Python: `não a == b` é `não (a == b)`.
- **Sem comparações encadeadas:** `a < b < c` seria calculado como `(a < b) < c`, que compara um lógico com um número. Em vez de um erro confuso na execução, o parser recusa a forma e sugere `a < b e b < c`.
- **Parênteses não viram nós:** a forma da árvore já guarda a ordem de cálculo. Por isso a árvore é *abstrata*.
- **Posição do operador:** em `a + b`, o nó guarda a posição do `+`. É para lá que as mensagens de erro de execução vão apontar.
- **Descida recursiva nos comandos:** cada comando (`var`, `se`, `enquanto`, `para`, `função`...) tem uma função que lê os tokens na ordem da gramática, em [`internal/parser/statements.go`](internal/parser/statements.go). As expressões dentro deles usam o Pratt parser.
- **Chamada e índice como operadores:** `f(x)` e `lista[i]` são operadores infixos com a maior precedência. Por isso `-f(x)` é `-(f(x))`, e `fs[0](x)` chama a função guardada em `fs[0]`.
- **Atribuição é um comando, e não uma expressão:** `se x = 1 { }` é um erro de sintaxe com a dica "Para comparar, use '=='", e não um bug silencioso, como em C. Só variáveis e elementos (`x`, `lista[0]`) aceitam `=`.
- **Toda variável começa com um valor:** `var x` sozinho é um erro. Escreva `var x = nulo`.
- **`pare`, `continue` e `retorne` conferidos na análise:** `pare` fora de um laço e `retorne` fora de uma função são erros de sintaxe, e não erros de execução. O corpo de uma função é um contexto novo: um `pare` dentro de uma função não sai do laço que está em volta dela.
- **`função nome(...)` e `função(...)`:** a declaração com nome equivale a guardar uma função anônima numa variável. O nome fica guardado na árvore para as mensagens de erro.
- **Vírgula no fim e várias linhas:** listas, dicionários, argumentos e parâmetros aceitam uma vírgula depois do último item. Dicionários podem ocupar várias linhas: o parser descarta os `;` que o lexer insere entre os pares.
- **`{` no início de um comando abre um bloco:** um dicionário só aparece onde se espera um valor, como em `var d = {}`.
- **Vários erros por vez:** depois de um erro, o parser descarta o resto do comando e continua no seguinte. Assim, um erro não gera uma cascata de erros falsos. Para achar o fim do comando, o parser conta as chaves abertas: o `}` de um dicionário ou de uma função escrita no meio do comando não é confundido com o fim do bloco. Um erro dentro de um bloco fica contido nele. A lista para em 10 erros.

## Roteiro

- [x] 1. Estrutura do projeto e integração contínua
- [x] 2. Tokens e lexer
- [x] 3. AST e Pratt parser de expressões
- [x] 4. Parser de comandos
- [ ] 5. Avaliador: valores, operadores, variáveis e controle de fluxo
- [ ] 6. Funções, recursão e closures
- [ ] 7. Listas, dicionários e funções nativas
- [ ] 8. Mensagens de erro, REPL e execução de arquivos
- [ ] 9. Fuzzing e cobertura de testes
- [ ] 10. Playground no navegador com WebAssembly
- [ ] 11. README final e revisão
