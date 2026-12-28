// Pacote playground executa programas para o playground no navegador. Fica
// separado do código WebAssembly (cmd/caju-wasm) para que os testes rodem
// no Go comum: cmd/caju-wasm só liga este pacote ao JavaScript.
package playground

import (
	"strings"
	"time"

	"github.com/DevMacielJr/caju/internal/diag"
	"github.com/DevMacielJr/caju/internal/evaluator"
	"github.com/DevMacielJr/caju/internal/object"
	"github.com/DevMacielJr/caju/internal/parser"
)

// Tipos de mensagem enviados à página.
const (
	KindOutput = "saida" // o que o programa escreveu com escreva()
	KindError  = "erro"  // um erro de sintaxe ou de execução, já formatado
	KindValue  = "valor" // o valor da última expressão, se não for nulo
)

// Send entrega uma mensagem à página.
type Send func(kind, text string)

// Run analisa e executa o programa. input é a entrada que leia() recebe,
// linha por linha. Devolve false se houve erro.
func Run(code, input string, send Send) bool {
	source := diag.NewSource("", code)
	program, errs := parser.Parse(code)
	if len(errs) > 0 {
		send(KindError, diag.Syntax(source, errs))
		return false
	}

	out := newBatcher(send, time.Now)
	ev := evaluator.New()
	ev.SetOutput(out)
	ev.SetInput(strings.NewReader(input))
	result, err := ev.Eval(program, object.NewEnvironment())
	_ = out.Flush()
	if err != nil {
		send(KindError, diag.Runtime(source, err))
		return false
	}
	if result != object.NULL {
		send(KindValue, object.Repr(result))
	}
	return true
}

const (
	flushSize  = 8 << 10
	flushEvery = 50 * time.Millisecond
)

// batcher junta a saída antes de enviá-la. Cada mensagem para a página tem
// um custo: um laço com escreva() mandaria milhares por segundo e travaria
// a página. Com o lote, a saída vai a cada 8 KB ou a cada 50 ms, o que vier
// primeiro, e ainda aparece enquanto o programa roda.
//
// O lote só é enviado no fim de um Write. Como cada escreva() faz um Write
// com o texto inteiro, um caractere de vários bytes nunca fica dividido
// entre duas mensagens, o que viraria lixo na conversão para texto do
// JavaScript.
type batcher struct {
	send Send
	now  func() time.Time
	buf  []byte
	last time.Time
}

func newBatcher(send Send, now func() time.Time) *batcher {
	return &batcher{send: send, now: now, last: now()}
}

func (b *batcher) Write(p []byte) (int, error) {
	b.buf = append(b.buf, p...)
	if len(b.buf) >= flushSize || b.now().Sub(b.last) >= flushEvery {
		_ = b.Flush()
	}
	return len(p), nil
}

// Flush envia o que estiver no lote. leia() o chama antes de ler.
func (b *batcher) Flush() error {
	b.last = b.now()
	if len(b.buf) == 0 {
		return nil
	}
	b.send(KindOutput, string(b.buf))
	b.buf = b.buf[:0]
	return nil
}
