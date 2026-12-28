package object

import (
	"errors"
	"testing"
)

func str(s string) *String    { return &String{Value: s} }
func num(n int64) *Integer    { return &Integer{Value: n} }
func dec(f float64) *Float    { return &Float{Value: f} }
func list(e ...Object) *List  { return &List{Elements: e} }
func keysOf(d *Dict) []string { return inspectKeys(d.Pairs()) }

func inspectKeys(pairs []DictPair) []string {
	keys := make([]string, len(pairs))
	for i, p := range pairs {
		keys[i] = Repr(p.Key)
	}
	return keys
}

func TestListInspect(t *testing.T) {
	tests := []struct {
		list *List
		want string
	}{
		{list(), "[]"},
		{list(num(1), str("a"), dec(2), True, NULL), `[1, "a", 2.0, verdadeiro, nulo]`},
		{list(list(num(1)), list()), "[[1], []]"},
	}
	for _, tt := range tests {
		if got := tt.list.Inspect(); got != tt.want {
			t.Errorf("Inspect() = %s, esperava %s", got, tt.want)
		}
		if tt.list.Type() != ListType {
			t.Errorf("Type() = %s", tt.list.Type())
		}
	}
}

func TestDictKeepsInsertionOrder(t *testing.T) {
	d := NewDict()
	d.Set(str("b"), num(1))
	d.Set(str("a"), num(2))
	d.Set(num(10), num(3))
	d.Set(True, num(4))
	// Mudar o valor de uma chave que já existe não muda a posição dela
	d.Set(str("b"), num(5))

	if got, want := d.Inspect(), `{"b": 5, "a": 2, 10: 3, verdadeiro: 4}`; got != want {
		t.Errorf("Inspect() = %s, esperava %s", got, want)
	}
	if d.Len() != 4 || d.Type() != DictType {
		t.Errorf("Len() = %d, Type() = %s", d.Len(), d.Type())
	}
	if v, ok := d.Get(str("b")); !ok || v.Inspect() != "5" {
		t.Errorf("Get(b) = %v, %v", v, ok)
	}
	if _, ok := d.Get(str("c")); ok {
		t.Error("Get(c) achou uma chave que não existe")
	}
}

func TestDictKeysOfDifferentTypesAreDifferent(t *testing.T) {
	d := NewDict()
	d.Set(num(1), str("inteiro"))
	d.Set(str("1"), str("texto"))
	d.Set(True, str("lógico"))
	d.Set(False, str("falso"))
	d.Set(num(0), str("zero"))
	if d.Len() != 5 {
		t.Errorf("Len() = %d, esperava 5: %s", d.Len(), d.Inspect())
	}
}

func TestDictDelete(t *testing.T) {
	d := NewDict()
	for _, k := range []string{"a", "b", "c"} {
		d.Set(str(k), str(k+k))
	}
	v, ok := d.Delete(str("b"))
	if !ok || v.Inspect() != "bb" {
		t.Errorf("Delete(b) = %v, %v", v, ok)
	}
	if _, ok := d.Delete(str("b")); ok {
		t.Error("Delete(b) duas vezes achou a chave")
	}
	if got := keysOf(d); len(got) != 2 || got[0] != `"a"` || got[1] != `"c"` {
		t.Errorf("chaves depois de Delete = %v", got)
	}
	// Uma chave removida e adicionada de novo vai para o fim
	d.Set(str("b"), num(1))
	if got := keysOf(d); got[2] != `"b"` {
		t.Errorf("chaves = %v, esperava b no fim", got)
	}
}

func TestDictPairsIsACopy(t *testing.T) {
	d := NewDict()
	d.Set(str("a"), num(1))
	pairs := d.Pairs()
	d.Set(str("b"), num(2))
	d.Delete(str("a"))
	if len(pairs) != 1 || Repr(pairs[0].Key) != `"a"` {
		t.Errorf("Pairs() mudou junto com o dicionário: %v", inspectKeys(pairs))
	}
}

func TestInspectCycles(t *testing.T) {
	l := list(num(1))
	l.Elements = append(l.Elements, l)
	if got := l.Inspect(); got != "[1, [...]]" {
		t.Errorf("lista que contém a si mesma: %s", got)
	}

	d := NewDict()
	d.Set(str("eu"), d)
	if got := d.Inspect(); got != `{"eu": {...}}` {
		t.Errorf("dicionário que contém a si mesmo: %s", got)
	}

	// A mesma lista em dois lugares não é um ciclo
	shared := list(num(1))
	twice := list(shared, shared)
	if got := twice.Inspect(); got != "[[1], [1]]" {
		t.Errorf("lista repetida: %s", got)
	}
}

func TestEqual(t *testing.T) {
	d1, d2, d3 := NewDict(), NewDict(), NewDict()
	d1.Set(str("a"), num(1))
	d1.Set(str("b"), list(num(2)))
	// A ordem das chaves não importa para a igualdade
	d2.Set(str("b"), list(dec(2)))
	d2.Set(str("a"), num(1))
	d3.Set(str("a"), num(1))
	d3.Set(str("c"), list(num(2)))

	fn := &Function{}
	tests := []struct {
		a, b Object
		want bool
	}{
		{num(1), num(1), true},
		{num(1), dec(1), true},
		{dec(0.5), num(0), false},
		{num(9007199254740993), num(9007199254740992), false},
		{num(1), str("1"), false},
		{str("a"), str("a"), true},
		{True, True, true},
		{True, False, false},
		{NULL, NULL, true},
		{NULL, False, false},
		{list(num(1), list(num(2))), list(num(1), list(num(2))), true},
		{list(num(1)), list(num(1), num(2)), false},
		{list(num(1)), list(num(2)), false},
		{list(), NULL, false},
		{d1, d2, true},
		{d1, d3, false},
		{d1, NewDict(), false},
		{d1, list(), false},
		{fn, fn, true},
		{fn, &Function{}, false},
	}
	for _, tt := range tests {
		if got := Equal(tt.a, tt.b); got != tt.want {
			t.Errorf("Equal(%s, %s) = %v, esperava %v", Repr(tt.a), Repr(tt.b), got, tt.want)
		}
	}
}

func TestEqualCycles(t *testing.T) {
	a := list(num(1))
	a.Elements = append(a.Elements, a)
	b := list(num(1))
	b.Elements = append(b.Elements, b)
	if !Equal(a, b) {
		t.Error("duas listas cíclicas com o mesmo conteúdo deveriam ser iguais")
	}
	c := list(num(2))
	c.Elements = append(c.Elements, c)
	if Equal(a, c) {
		t.Error("listas cíclicas com conteúdos diferentes deveriam ser diferentes")
	}
}

func TestBuiltin(t *testing.T) {
	b := &Builtin{Name: "dobro", Fn: func(args []Object) (Object, error) {
		if len(args) != 1 {
			return nil, errors.New("um argumento")
		}
		return num(2 * args[0].(*Integer).Value), nil
	}}
	if b.Type() != FunctionType || b.Inspect() != "<função nativa dobro>" {
		t.Errorf("Type() = %s, Inspect() = %s", b.Type(), b.Inspect())
	}
	if v, err := b.Fn([]Object{num(21)}); err != nil || v.Inspect() != "42" {
		t.Errorf("dobro(21) = %v, %v", v, err)
	}
}
