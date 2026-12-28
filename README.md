# Caju

Caju é uma linguagem de programação pequena, com palavras-chave em português, e um interpretador escrito em Go do zero, sem geradores de parser. O nome homenageia o caju, símbolo do Rio Grande do Norte.

> 🚧 **Em construção.** O lexer está pronto. A linguagem ainda não executa programas. Veja o [roteiro](#roteiro).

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
- **Erros como tokens:** um erro léxico vira um token `Illegal` com a mensagem e a posição, e a leitura continua. Assim, o parser pode relatar vários erros de uma vez.
- **Mensagens com dica:** `!`, `&&` e aspas simples recebem uma sugestão, como "Para negar, use 'não'".
- **Sinônimos sem acento:** `funcao`, `senao` e `nao` valem como `função`, `senão` e `não`.
- **Números:** `3.14` é decimal, mas `3.` não é aceito. O sinal de `-7` é um operador, e o parser monta o número negativo. `12abc` é um erro, e não o número 12 seguido do nome `abc`.

## Roteiro

- [x] 1. Estrutura do projeto e integração contínua
- [x] 2. Tokens e lexer
- [ ] 3. AST e Pratt parser de expressões
- [ ] 4. Parser de comandos
- [ ] 5. Avaliador: valores, operadores, variáveis e controle de fluxo
- [ ] 6. Funções, recursão e closures
- [ ] 7. Listas, dicionários e funções nativas
- [ ] 8. Mensagens de erro, REPL e execução de arquivos
- [ ] 9. Fuzzing e cobertura de testes
- [ ] 10. Playground no navegador com WebAssembly
- [ ] 11. README final e revisão
