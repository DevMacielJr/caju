package evaluator

import (
	"strings"
	"testing"
)

func runLimited(t *testing.T, l Limits, src string) error {
	t.Helper()
	ev := New()
	ev.SetLimits(l)
	_, err := runWith(t, ev, src)
	return err
}

func TestStepLimit(t *testing.T) {
	l := Limits{MaxSteps: 100}
	tests := map[string]string{
		"enquanto infinito": "enquanto verdadeiro { }",
		"para longo":        "para i em intervalo(1000) { }",
		"recursão longa":    "função f(n) { se n == 0 { retorne 0 }\nretorne f(n - 1) }\nf(500)",
	}
	for name, src := range tests {
		err := runLimited(t, l, src)
		if err == nil || !strings.Contains(err.Error(), "o programa passou do limite de 100 passos") {
			t.Errorf("%s: %v", name, err)
		}
	}
	// Dentro do limite, nada muda
	if err := runLimited(t, l, "para i em intervalo(99) { }"); err != nil {
		t.Errorf("99 voltas: %v", err)
	}
	// O padrão é sem limite de passos
	if _, err := run(t, "var i = 0\nenquanto i < 100000 { i = i + 1 }"); err != nil {
		t.Errorf("sem limite: %v", err)
	}
}

// O limite vale para cada execução: no REPL, cada entrada recomeça a conta.
func TestStepsResetEachEval(t *testing.T) {
	ev := New()
	ev.SetLimits(Limits{MaxSteps: 50})
	for i := range 3 {
		if _, err := runWith(t, ev, "para x em intervalo(40) { }"); err != nil {
			t.Fatalf("execução %d: %v", i+1, err)
		}
	}
}

func TestTextLimit(t *testing.T) {
	l := Limits{MaxTextSize: 10}
	err := runLimited(t, l, `var s = "ab"`+"\nenquanto verdadeiro { s = s + s }")
	if err == nil || !strings.Contains(err.Error(), "linha 2, coluna 29: o texto ficaria grande demais: o limite é de 10 bytes") {
		t.Errorf("erro: %v", err)
	}
	if err := runLimited(t, l, `"12345" + "67890"`); err != nil {
		t.Errorf("exatamente no limite: %v", err)
	}
	// O padrão segura um texto que dobra a cada volta
	_, err = run(t, `var s = "a"`+"\nenquanto verdadeiro { s = s + s }")
	if err == nil || !strings.Contains(err.Error(), "o limite é de 100000000 bytes") {
		t.Errorf("limite padrão: %v", err)
	}
}

func TestRangeLimit(t *testing.T) {
	err := runLimited(t, Limits{MaxRangeSize: 5}, "intervalo(6)")
	if err == nil || !strings.Contains(err.Error(), "o intervalo teria 6 elementos; o limite é 5") {
		t.Errorf("erro: %v", err)
	}
	// Zero quer dizer sem limite
	if err := runLimited(t, Limits{}, "intervalo(20000000)"); err != nil {
		t.Errorf("sem limite: %v", err)
	}
}
