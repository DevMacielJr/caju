package object

// BuiltinFunction é a implementação em Go de uma função nativa. Um erro
// devolvido aqui vira um erro de execução na posição da chamada.
type BuiltinFunction func(args []Object) (Object, error)

// Builtin é uma função nativa, como escreva ou tamanho: escrita em Go, mas
// chamada como qualquer função do Caju. Para tipo(), ela também é uma
// "função".
type Builtin struct {
	Name string
	Fn   BuiltinFunction
}

func (b *Builtin) Type() Type      { return FunctionType }
func (b *Builtin) Inspect() string { return "<função nativa " + b.Name + ">" }
