//go:build js && wasm

// Comando caju-wasm é o interpretador compilado para WebAssembly, usado pelo
// playground (web/). Ele roda dentro de um Web Worker: o worker põe o código
// em globalThis.cajuEntrada, inicia o programa e repassa à página as
// mensagens que ele manda com postMessage. Cada execução usa um worker novo,
// e o botão "Parar" encerra o worker, o que interrompe qualquer laço.
//
// Compile com:
//
//	GOOS=js GOARCH=wasm go build -o caju.wasm ./cmd/caju-wasm
//
// ou gere o site inteiro com go run ./tools/site.
package main

import (
	"syscall/js"
	"time"

	"github.com/DevMacielJr/caju/internal/playground"
)

func main() {
	input := js.Global().Get("cajuEntrada")
	post := func(msg map[string]any) {
		js.Global().Call("postMessage", msg)
	}
	run(input.Get("codigo").String(), input.Get("entrada").String(), post)
}

// run executa o programa e termina com a mensagem "fim", que diz se deu
// certo e quanto tempo levou.
func run(code, input string, post func(map[string]any)) {
	start := time.Now()
	ok := playground.Run(code, input, func(kind, text string) {
		post(map[string]any{"tipo": kind, "texto": text})
	})
	post(map[string]any{
		"tipo": "fim",
		"ok":   ok,
		"ms":   float64(time.Since(start).Microseconds()) / 1000,
	})
}
