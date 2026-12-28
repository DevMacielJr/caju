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
func (l *List) Inspect() string { return inspect(l) }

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
func (d *Dict) Inspect() string { return inspect(d) }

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

// maxInspectSize limita o texto de Inspect, em bytes. Uma lista pequena na
// memória pode ter um texto enorme: depois de a = [a, a] repetido 30 vezes,
// a lista tem 31 objetos, mas o texto teria 2^30 cópias de [1]. Sem o
// limite, escreva(a) esgotaria a memória. É o mesmo limite dos textos do
// avaliador (evaluator.DefaultLimits.MaxTextSize). É uma variável só para
// que os testes usem um limite pequeno.
var maxInspectSize = 100_000_000

// maxInspectDepth limita os níveis que Inspect desce. A impressão é
// recursiva, e uma lista com milhões de níveis, criada por l = [l] num
// laço, estouraria a pilha do Go. Depois do limite, o texto é cortado,
// como no limite de tamanho. (Equal não tem limite: é iterativa.)
var maxInspectDepth = 10_000

// inspect mostra listas e dicionários, com os textos de dentro entre aspas:
// [1, "a"]. Uma coleção que contém a si mesma aparece como [...] ou {...},
// sem travar o programa numa recursão infinita. Um texto que passaria de
// maxInspectSize, ou que desceria mais de maxInspectDepth níveis, é cortado
// e termina com "…".
func inspect(obj Object) string {
	p := &printer{seen: map[Object]bool{}}
	p.write(obj)
	if p.full {
		p.b.WriteString("…")
	}
	return p.b.String()
}

type printer struct {
	b strings.Builder
	// seen guarda as coleções que estão sendo mostradas agora, do nível de
	// fora até o atual
	seen map[Object]bool
	// full fica verdadeiro quando o texto chega a um limite; daí em diante,
	// nada mais é escrito
	full bool
	// depth é o nível atual dentro das coleções
	depth int
}

func (p *printer) str(s string) {
	if p.full {
		return
	}
	if p.b.Len()+len(s) > maxInspectSize {
		p.full = true
		return
	}
	p.b.WriteString(s)
}

func (p *printer) write(obj Object) {
	if p.full {
		return
	}
	if p.depth >= maxInspectDepth {
		p.full = true
		return
	}
	p.depth++
	defer func() { p.depth-- }()
	switch v := obj.(type) {
	case *List:
		if p.seen[v] {
			p.str("[...]")
			return
		}
		p.seen[v] = true
		defer delete(p.seen, v)
		p.str("[")
		for i, e := range v.Elements {
			if i > 0 {
				p.str(", ")
			}
			p.write(e)
		}
		p.str("]")
	case *Dict:
		if p.seen[v] {
			p.str("{...}")
			return
		}
		p.seen[v] = true
		defer delete(p.seen, v)
		p.str("{")
		for i, pair := range v.Pairs() {
			if i > 0 {
				p.str(", ")
			}
			p.write(pair.Key)
			p.str(": ")
			p.write(pair.Value)
		}
		p.str("}")
	default:
		p.str(Repr(obj))
	}
}
