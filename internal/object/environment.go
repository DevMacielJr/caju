package object

// Environment guarda as variáveis de um escopo. Cada bloco { } cria um
// ambiente novo, ligado ao de fora por outer. Para achar uma variável, o
// avaliador procura no ambiente atual e, se não encontrar, sobe a cadeia até
// o ambiente global. É o escopo léxico: o que vale é onde a variável foi
// declarada no texto do programa.
//
//	var x = 1          // global: {x}
//	se verdadeiro {
//	    var y = 2      // bloco: {y} -> global
//	    x = x + y      // acha x no global
//	}
//	                   // y não existe mais aqui
type Environment struct {
	store map[string]Object
	outer *Environment
}

// NewEnvironment cria o ambiente global, sem ambiente de fora.
func NewEnvironment() *Environment {
	return &Environment{store: map[string]Object{}}
}

// NewEnclosed cria um ambiente dentro de outer, para um bloco.
func NewEnclosed(outer *Environment) *Environment {
	env := NewEnvironment()
	env.outer = outer
	return env
}

// Get procura a variável neste ambiente e nos de fora.
func (e *Environment) Get(name string) (Object, bool) {
	for env := e; env != nil; env = env.outer {
		if obj, ok := env.store[name]; ok {
			return obj, true
		}
	}
	return nil, false
}

// Define cria a variável neste ambiente. Devolve false se ela já existir
// neste mesmo ambiente. Declarar o mesmo nome em um bloco de dentro é
// permitido: a variável de dentro esconde a de fora até o bloco terminar.
func (e *Environment) Define(name string, value Object) bool {
	if _, exists := e.store[name]; exists {
		return false
	}
	e.store[name] = value
	return true
}

// Assign muda o valor de uma variável que já existe, neste ambiente ou em
// um de fora. Devolve false se ela não existir em nenhum.
func (e *Environment) Assign(name string, value Object) bool {
	for env := e; env != nil; env = env.outer {
		if _, ok := env.store[name]; ok {
			env.store[name] = value
			return true
		}
	}
	return false
}
