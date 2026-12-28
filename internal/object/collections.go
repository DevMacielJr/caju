package object

import (
	"strings"
)

const (
	ListType Type = "lista"
	DictType Type = "dicionário"
)

// List é uma lista de valores. Listas são mutáveis e passadas por
// referência, como em Python: depois de "var b = a", a e b são a mesma
// lista, e adicione(b, 1) também muda a.
type List struct {
	Elements []Object
}

func (l *List) Type() Type      { return ListType }
func (l *List) Inspect() string { return inspect(l, map[Object]bool{}) }

// HashKey identifica uma chave de dicionário. Dois valores iguais têm a
// mesma HashKey: o texto "a" sempre vira {StringType, "a"}.
type HashKey struct {
	Type Type
	Int  int64
	Str  string
}

// Hashable é implementado pelos tipos que podem ser chaves de dicionário:
// inteiro, texto e lógico. Decimais ficam de fora porque 0.1 + 0.2 não é
// igual a 0.3: uma chave decimal seria uma fonte de erros difíceis de
// achar. Listas e dicionários ficam de fora porque mudam: a chave de um
// item mudaria depois de guardado.
type Hashable interface {
	Object
	HashKey() HashKey
}

func (i *Integer) HashKey() HashKey { return HashKey{Type: IntegerType, Int: i.Value} }
func (s *String) HashKey() HashKey  { return HashKey{Type: StringType, Str: s.Value} }
func (b *Boolean) HashKey() HashKey {
	if b.Value {
		return HashKey{Type: BooleanType, Int: 1}
	}
	return HashKey{Type: BooleanType}
}

// DictPair é um par guardado no dicionário. A chave original fica guardada
// para que chaves() e escreva() a mostrem como foi escrita.
type DictPair struct {
	Key   Hashable
	Value Object
}

// Dict é um dicionário que mantém a ordem de inserção, como em Python: um
// map do Go, para achar a chave rápido, e uma lista com a ordem das chaves.
// Também é mutável e passado por referência.
type Dict struct {
	pairs map[HashKey]DictPair
	order []HashKey
}

// NewDict cria um dicionário vazio.
func NewDict() *Dict {
	return &Dict{pairs: map[HashKey]DictPair{}}
}

func (d *Dict) Type() Type      { return DictType }
func (d *Dict) Inspect() string { return inspect(d, map[Object]bool{}) }

// Len devolve o número de pares.
func (d *Dict) Len() int { return len(d.order) }

// Get devolve o valor da chave.
func (d *Dict) Get(key Hashable) (Object, bool) {
	pair, ok := d.pairs[key.HashKey()]
	return pair.Value, ok
}

// Set guarda o valor da chave. Uma chave nova vai para o fim da ordem; uma
// chave que já existe mantém a sua posição.
func (d *Dict) Set(key Hashable, value Object) {
	hk := key.HashKey()
	if _, exists := d.pairs[hk]; !exists {
		d.order = append(d.order, hk)
	}
	d.pairs[hk] = DictPair{Key: key, Value: value}
}

// Delete remove a chave e devolve o valor que ela tinha.
func (d *Dict) Delete(key Hashable) (Object, bool) {
	hk := key.HashKey()
	pair, ok := d.pairs[hk]
	if !ok {
		return nil, false
	}
	delete(d.pairs, hk)
	for i, k := range d.order {
		if k == hk {
			d.order = append(d.order[:i], d.order[i+1:]...)
			break
		}
	}
	return pair.Value, true
}

// Pairs devolve os pares na ordem de inserção. É uma cópia: mudar o
// dicionário depois não muda a lista devolvida.
func (d *Dict) Pairs() []DictPair {
	pairs := make([]DictPair, len(d.order))
	for i, hk := range d.order {
		pairs[i] = d.pairs[hk]
	}
	return pairs
}

// inspect mostra listas e dicionários, com os textos de dentro entre aspas:
// [1, "a"]. seen guarda as coleções que já estão sendo mostradas, para que
// uma lista que contém a si mesma apareça como [...], e não trave o
// programa em uma recursão infinita.
func inspect(obj Object, seen map[Object]bool) string {
	switch v := obj.(type) {
	case *List:
		if seen[v] {
			return "[...]"
		}
		seen[v] = true
		defer delete(seen, v)
		parts := make([]string, len(v.Elements))
		for i, e := range v.Elements {
			parts[i] = inspect(e, seen)
		}
		return "[" + strings.Join(parts, ", ") + "]"
	case *Dict:
		if seen[v] {
			return "{...}"
		}
		seen[v] = true
		defer delete(seen, v)
		pairs := v.Pairs()
		parts := make([]string, len(pairs))
		for i, p := range pairs {
			parts[i] = inspect(p.Key, seen) + ": " + inspect(p.Value, seen)
		}
		return "{" + strings.Join(parts, ", ") + "}"
	default:
		return Repr(obj)
	}
}
