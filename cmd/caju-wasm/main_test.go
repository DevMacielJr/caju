//go:build js && wasm

package main

import (
	"syscall/js"
	"testing"
)

// O teste roda dentro do Node, compilado para WebAssembly (veja o README):
// confere o caminho inteiro de main, da variável global à postMessage, com
// as conversões entre valores do Go e do JavaScript.
func TestMain(t *testing.T) {
	var got []js.Value
	postMessage := js.FuncOf(func(_ js.Value, args []js.Value) any {
		got = append(got, args[0])
		return nil
	})
	defer postMessage.Release()
	js.Global().Set("postMessage", postMessage)
	js.Global().Set("cajuEntrada", map[string]any{
		"codigo":  "escreva(\"olá, \" + leia())\n[1, 2]",
		"entrada": "Caju\n",
	})

	main()

	want := []struct{ tipo, texto string }{
		{"saida", "olá, Caju\n"},
		{"valor", "[1, 2]"},
	}
	if len(got) != len(want)+1 {
		t.Fatalf("%d mensagens, esperava %d", len(got), len(want)+1)
	}
	for i, w := range want {
		if tipo, texto := got[i].Get("tipo").String(), got[i].Get("texto").String(); tipo != w.tipo || texto != w.texto {
			t.Errorf("mensagem %d: %s %q, esperava %s %q", i, tipo, texto, w.tipo, w.texto)
		}
	}
	end := got[len(got)-1]
	if end.Get("tipo").String() != "fim" || !end.Get("ok").Bool() || end.Get("ms").Float() < 0 {
		t.Errorf("mensagem final: tipo %s, ok %v", end.Get("tipo").String(), end.Get("ok").Bool())
	}
}

func TestRunError(t *testing.T) {
	var got []map[string]any
	run("1 +", "", func(msg map[string]any) { got = append(got, msg) })
	if len(got) != 2 || got[0]["tipo"] != "erro" || got[1]["ok"] != false {
		t.Errorf("mensagens: %v", got)
	}
}
