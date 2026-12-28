package object

import (
	"math"
	"testing"
)

func TestInspectAndRepr(t *testing.T) {
	tests := []struct {
		obj     Object
		typ     Type
		inspect string
		repr    string
	}{
		{&Integer{Value: -42}, IntegerType, "-42", "-42"},
		{&Float{Value: 2}, FloatType, "2.0", "2.0"},
		{&Float{Value: 3.14}, FloatType, "3.14", "3.14"},
		{&Float{Value: 1e21}, FloatType, "1e+21", "1e+21"},
		{&Float{Value: math.Inf(1)}, FloatType, "+Inf", "+Inf"},
		{&String{Value: "olá\n"}, StringType, "olá\n", `"olá\n"`},
		{True, BooleanType, "verdadeiro", "verdadeiro"},
		{False, BooleanType, "falso", "falso"},
		{NULL, NullType, "nulo", "nulo"},
	}
	for _, tt := range tests {
		if tt.obj.Type() != tt.typ || tt.obj.Inspect() != tt.inspect || Repr(tt.obj) != tt.repr {
			t.Errorf("%#v: recebeu tipo %s, Inspect %q e Repr %q",
				tt.obj, tt.obj.Type(), tt.obj.Inspect(), Repr(tt.obj))
		}
	}
}

func TestNativeBool(t *testing.T) {
	if NativeBool(true) != True || NativeBool(false) != False {
		t.Error("NativeBool deve devolver as instâncias únicas True e False")
	}
}

func TestEnvironment(t *testing.T) {
	global := NewEnvironment()
	if !global.Define("x", &Integer{Value: 1}) {
		t.Fatal("a primeira declaração de x deveria funcionar")
	}
	if global.Define("x", &Integer{Value: 2}) {
		t.Error("declarar x de novo no mesmo ambiente deveria falhar")
	}

	inner := NewEnclosed(global)
	if v, ok := inner.Get("x"); !ok || v.Inspect() != "1" {
		t.Errorf("o ambiente de dentro deveria enxergar x = 1, recebeu %v", v)
	}
	// Assign muda a variável onde ela foi declarada
	if !inner.Assign("x", &Integer{Value: 5}) {
		t.Fatal("atribuir a x pelo ambiente de dentro deveria funcionar")
	}
	if v, _ := global.Get("x"); v.Inspect() != "5" {
		t.Errorf("x deveria valer 5 no global, recebeu %v", v)
	}
	// Uma declaração no ambiente de dentro esconde a de fora
	if !inner.Define("x", &Integer{Value: 9}) {
		t.Fatal("declarar x no ambiente de dentro deveria funcionar")
	}
	if v, _ := inner.Get("x"); v.Inspect() != "9" {
		t.Errorf("dentro, x deveria valer 9, recebeu %v", v)
	}
	if v, _ := global.Get("x"); v.Inspect() != "5" {
		t.Errorf("fora, x deveria continuar 5, recebeu %v", v)
	}

	if _, ok := inner.Get("nada"); ok {
		t.Error("Get de uma variável inexistente deveria falhar")
	}
	if inner.Assign("nada", NULL) {
		t.Error("Assign de uma variável inexistente deveria falhar")
	}
}

func TestFunction(t *testing.T) {
	named := &Function{Name: "fatorial"}
	anon := &Function{}
	if named.Type() != FunctionType {
		t.Errorf("tipo: recebeu %s", named.Type())
	}
	if named.Inspect() != "<função fatorial>" || named.Describe() != "a função fatorial" {
		t.Errorf("função com nome: Inspect %q, Describe %q", named.Inspect(), named.Describe())
	}
	if anon.Inspect() != "<função anônima>" || anon.Describe() != "a função anônima" {
		t.Errorf("função anônima: Inspect %q, Describe %q", anon.Inspect(), anon.Describe())
	}
}

func TestFrameName(t *testing.T) {
	if got := (&Function{Name: "f"}).FrameName(); got != "f" {
		t.Errorf("FrameName() = %q", got)
	}
	if got := (&Function{}).FrameName(); got != "função anônima" {
		t.Errorf("FrameName() = %q", got)
	}
}
