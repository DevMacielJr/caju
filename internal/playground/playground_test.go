package playground

import (
	"strings"
	"testing"
	"time"
)

type message struct{ kind, text string }

func collect(code, input string) ([]message, bool) {
	var msgs []message
	ok := Run(code, input, func(kind, text string) {
		msgs = append(msgs, message{kind, text})
	})
	return msgs, ok
}

func TestRun(t *testing.T) {
	msgs, ok := collect(`escreva("olá")`+"\nvar n = leia()\nn + \"!\"", "Ana\n")
	want := []message{{KindOutput, "olá\n"}, {KindValue, `"Ana!"`}}
	if !ok || len(msgs) != len(want) {
		t.Fatalf("ok = %v, mensagens %q", ok, msgs)
	}
	for i := range want {
		if msgs[i] != want[i] {
			t.Errorf("mensagem %d: %q, esperava %q", i, msgs[i], want[i])
		}
	}

	// nulo não aparece como valor
	if msgs, ok := collect("var x = 1", ""); !ok || len(msgs) != 0 {
		t.Errorf("declaração: %v %q", ok, msgs)
	}
}

func TestRunErrors(t *testing.T) {
	msgs, ok := collect("var x = = 1", "")
	if ok || len(msgs) != 1 || msgs[0].kind != KindError ||
		!strings.HasPrefix(msgs[0].text, "Erro de sintaxe na linha 1, coluna 9:\n  1 | var x = = 1\n") {
		t.Errorf("erro de sintaxe: %v %q", ok, msgs)
	}

	// A saída anterior chega antes do erro
	msgs, ok = collect("escreva(1)\nescreva(2)\n1 // 0", "")
	if ok || len(msgs) != 2 || msgs[0] != (message{KindOutput, "1\n2\n"}) || msgs[1].kind != KindError ||
		!strings.Contains(msgs[1].text, "Divisão por zero.") {
		t.Errorf("erro de execução: %v %q", ok, msgs)
	}
}

// A saída vai em lotes: por tamanho, por tempo e no fim.
func TestBatcher(t *testing.T) {
	var sent []string
	clock := time.Unix(0, 0)
	b := newBatcher(func(_, text string) { sent = append(sent, text) }, func() time.Time { return clock })

	_, _ = b.Write([]byte("a"))
	_, _ = b.Write([]byte("b"))
	if len(sent) != 0 {
		t.Fatalf("enviou cedo demais: %q", sent)
	}
	clock = clock.Add(flushEvery)
	_, _ = b.Write([]byte("ç"))
	if len(sent) != 1 || sent[0] != "abç" {
		t.Fatalf("depois de 50 ms: %q", sent)
	}
	_, _ = b.Write([]byte(strings.Repeat("x", flushSize)))
	if len(sent) != 2 || len(sent[1]) != flushSize {
		t.Fatalf("depois de 8 KB: %d mensagens", len(sent))
	}
	_ = b.Flush()
	_ = b.Flush()
	if len(sent) != 2 {
		t.Errorf("Flush com o lote vazio enviou algo: %q", sent[2:])
	}
	_, _ = b.Write([]byte("fim"))
	_ = b.Flush()
	if sent[len(sent)-1] != "fim" {
		t.Errorf("Flush final: %q", sent)
	}
}

// Um laço que escreve muito manda poucas mensagens grandes.
func TestManyWritesFewMessages(t *testing.T) {
	msgs, ok := collect("para i em intervalo(20000) { escreva(i) }", "")
	if !ok {
		t.Fatal(msgs)
	}
	total := 0
	for _, m := range msgs {
		total += len(m.text)
	}
	// 108.890 bytes em lotes de 8 KB são 14 mensagens; a folga cobre os envios
	// por tempo numa máquina lenta, como a CI com -race
	if len(msgs) > 40 || total != 108890 {
		t.Errorf("%d mensagens com %d bytes", len(msgs), total)
	}
}
