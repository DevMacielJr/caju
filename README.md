# Caju

Caju é uma linguagem de programação pequena, com palavras-chave em português, e um interpretador escrito em Go do zero, sem geradores de parser. O nome homenageia o caju, símbolo do Rio Grande do Norte.

> 🚧 **Em construção.** A estrutura do projeto e a integração contínua estão prontas. A linguagem ainda não executa programas. Veja o [roteiro](#roteiro).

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

## Roteiro

- [x] 1. Estrutura do projeto e integração contínua
- [ ] 2. Tokens e lexer
- [ ] 3. AST e Pratt parser de expressões
- [ ] 4. Parser de comandos
- [ ] 5. Avaliador: valores, operadores, variáveis e controle de fluxo
- [ ] 6. Funções, recursão e closures
- [ ] 7. Listas, dicionários e funções nativas
- [ ] 8. Mensagens de erro, REPL e execução de arquivos
- [ ] 9. Fuzzing e cobertura de testes
- [ ] 10. Playground no navegador com WebAssembly
- [ ] 11. README final e revisão
