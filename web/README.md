# Playground

A página do playground do Caju. O interpretador roda no navegador, compilado para WebAssembly, sem servidor.

Para gerar o site e abrir localmente, na raiz do projeto:

```bash
go run ./tools/site -serve    # gera em _site e serve em http://localhost:8080
```

## Arquivos

| Arquivo | O que faz |
| --- | --- |
| `index.html`, `style.css` | A página |
| `app.js` | O editor, os exemplos, o link para compartilhar e o controle das execuções |
| `worker.js` | O Web Worker que executa um programa |
| `wasm_exec.js` | A ponte entre o JavaScript e o Go compilado para WebAssembly; não é escrito por nós (veja abaixo) |

O gerador ([`tools/site`](../tools/site)) acrescenta `caju.wasm`, compilado de [`cmd/caju-wasm`](../cmd/caju-wasm), e `examples.json`, com os programas de [`examples`](../examples).

## Como uma execução funciona

1. Ao abrir a página, `app.js` baixa e compila `caju.wasm` uma vez (`WebAssembly.compileStreaming`).
2. **Executar** cria um Web Worker novo e manda para ele o módulo compilado, o código e a entrada para `leia()`.
3. O worker inicia o Go. O programa (`cmd/caju-wasm`) lê o código, executa com o pacote [`internal/playground`](../internal/playground) e responde com `postMessage`: `saida`, `erro`, `valor` e, no fim, `fim`.
4. **Parar** chama `worker.terminate()`. Um laço infinito não tem como ser interrompido de dentro, mas o navegador sempre consegue encerrar um worker. Como cada execução usa um worker novo, nada sobra da anterior.

O interpretador roda fora da thread da página, então mesmo um `enquanto verdadeiro { }` não trava a aba: a página continua respondendo e o botão **Parar** funciona.

## Origem do `wasm_exec.js`

`wasm_exec.js` é copiado, sem nenhuma alteração, do Go 1.27.5, a mesma versão do `toolchain` do `go.mod`, que compila o `caju.wasm`:

```bash
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" web/wasm_exec.js
```

O arquivo pertence ao projeto Go e segue a licença BSD do Go, indicada no cabeçalho. Ele muda entre versões do Go, e um `wasm_exec.js` de outra versão quebra o playground sem uma mensagem clara. Por isso o gerador do site compara este arquivo, byte a byte, com o do Go que está compilando, e para com um erro se forem diferentes. Ao atualizar o Go, rode o `cp` acima de novo.
