// Pacote object define os valores que existem durante a execução de um
// programa Caju: números, textos, lógicos e nulo (neste arquivo), funções,
// listas e dicionários (collections.go) e funções nativas (builtin.go).
//
// A árvore sintática descreve o código; estes objetos são o que o código
// calcula. O literal 42 na árvore vira um *Integer com Value 42.
package object

import (
	"math"
	"strconv"
	"strings"

	"github.com/DevMacielJr/caju/internal/ast"
)

// Type é o nome do tipo, como aparece nas mensagens de erro e na função
// nativa tipo().
type Type string

const (
	IntegerType  Type = "inteiro"
	FloatType    Type = "decimal"
	StringType   Type = "texto"
	BooleanType  Type = "lógico"
	NullType     Type = "nulo"
	FunctionType Type = "função"
)

// Object é qualquer valor do Caju.
type Object interface {
	Type() Type
	// Inspect devolve o valor como escreva() vai mostrar: textos sem aspas.
	Inspect() string
}

// Integer é um número inteiro de 64 bits.
type Integer struct {
	Value int64
}

func (i *Integer) Type() Type      { return IntegerType }
func (i *Integer) Inspect() string { return strconv.FormatInt(i.Value, 10) }

// Float é um número decimal de 64 bits (IEEE 754), o float64 do Go.
type Float struct {
	Value float64
}

func (f *Float) Type() Type { return FloatType }

// Inspect mostra o menor texto que representa o número exatamente e sempre
// com uma parte decimal: 2.0, e não 2, para não se confundir com um inteiro.
// Por isso 0.1 + 0.2 aparece como 0.30000000000000004, como em Python.
func (f *Float) Inspect() string {
	s := strconv.FormatFloat(f.Value, 'g', -1, 64)
	if math.IsInf(f.Value, 0) || math.IsNaN(f.Value) || strings.ContainsAny(s, ".e") {
		return s
	}
	return s + ".0"
}

// String é um texto. O Value guarda os bytes em UTF-8, como toda string do
// Go.
type String struct {
	Value string
}

func (s *String) Type() Type      { return StringType }
func (s *String) Inspect() string { return s.Value }

// Boolean é verdadeiro ou falso. Existem só dois valores, True e False, que
// são reaproveitados: não há motivo para criar um objeto novo a cada
// comparação.
type Boolean struct {
	Value bool
}

func (b *Boolean) Type() Type { return BooleanType }
func (b *Boolean) Inspect() string {
	if b.Value {
		return "verdadeiro"
	}
	return "falso"
}

// Null é o valor nulo. Também existe uma única instância, NULL.
type Null struct{}

func (n *Null) Type() Type      { return NullType }
func (n *Null) Inspect() string { return "nulo" }

// Function é uma função criada pelo programa, com função nome(...) { } ou
// função(...) { }.
//
// Env é o ambiente em que a função foi criada, e não o de quem a chama. É
// isso que faz uma closure funcionar: a função "lembra" das variáveis que
// existiam em volta dela, mesmo depois que o bloco onde foi criada terminou.
//
//	função contador() {
//	    var total = 0
//	    retorne função() {   // Env desta função contém total
//	        total = total + 1
//	        retorne total
//	    }
//	}
type Function struct {
	Parameters []*ast.Identifier
	Body       *ast.BlockStatement
	Env        *Environment
	// Name é o nome da declaração, ou "" se a função for anônima
	Name string
}

func (f *Function) Type() Type { return FunctionType }
func (f *Function) Inspect() string {
	if f.Name == "" {
		return "<função anônima>"
	}
	return "<função " + f.Name + ">"
}

// Describe devolve como as mensagens de erro chamam a função: "a função
// fatorial" ou "a função anônima".
func (f *Function) Describe() string {
	if f.Name == "" {
		return "a função anônima"
	}
	return "a função " + f.Name
}

// FrameName devolve como o rastro de um erro chama a função: "fatorial" ou
// "função anônima".
func (f *Function) FrameName() string {
	if f.Name == "" {
		return "função anônima"
	}
	return f.Name
}

var (
	True  = &Boolean{Value: true}
	False = &Boolean{Value: false}
	NULL  = &Null{}
)

// NativeBool converte um bool do Go no valor lógico do Caju.
func NativeBool(b bool) *Boolean {
	if b {
		return True
	}
	return False
}

// Repr mostra o valor como ele seria escrito no código: textos entre aspas.
// O REPL usa Repr para que "1" e 1 não pareçam iguais.
func Repr(obj Object) string {
	if s, ok := obj.(*String); ok {
		return ast.Quote(s.Value)
	}
	return obj.Inspect()
}
