// Pacote token define as unidades léxicas da linguagem Caju: o que o lexer
// produz e o parser consome.
package token

import "fmt"

// Type identifica a categoria de um token.
type Type int

const (
	// Illegal marca um erro léxico. O Literal do token traz a mensagem.
	Illegal Type = iota
	// EOF marca o fim do código-fonte.
	EOF

	// Literais e nomes
	Ident  // nome, idade, fatorial
	Int    // 42
	Float  // 3.14
	String // "olá"

	// Operadores
	Assign      // =
	Plus        // +
	Minus       // -
	Star        // *
	Slash       // /
	DoubleSlash // //
	Percent     // %
	Equal       // ==
	NotEqual    // !=
	Less        // <
	LessEq      // <=
	Greater     // >
	GreaterEq   // >=

	// Delimitadores
	Comma     // ,
	Colon     // :
	Semicolon // ; ou fim de linha
	LParen    // (
	RParen    // )
	LBrace    // {
	RBrace    // }
	LBracket  // [
	RBracket  // ]

	// Palavras-chave
	Var
	Function
	Return
	If
	Else
	While
	For
	In
	Break
	Continue
	True
	False
	Null
	And
	Or
	Not
)

// names traz a descrição de cada tipo usada nas mensagens de erro,
// como em "esperava ')', encontrou fim do arquivo".
var names = map[Type]string{
	Illegal: "token inválido",
	EOF:     "fim do arquivo",

	Ident:  "nome",
	Int:    "número inteiro",
	Float:  "número decimal",
	String: "texto",

	Assign:      "'='",
	Plus:        "'+'",
	Minus:       "'-'",
	Star:        "'*'",
	Slash:       "'/'",
	DoubleSlash: "'//'",
	Percent:     "'%'",
	Equal:       "'=='",
	NotEqual:    "'!='",
	Less:        "'<'",
	LessEq:      "'<='",
	Greater:     "'>'",
	GreaterEq:   "'>='",

	Comma:     "','",
	Colon:     "':'",
	Semicolon: "';' ou fim de linha",
	LParen:    "'('",
	RParen:    "')'",
	LBrace:    "'{'",
	RBrace:    "'}'",
	LBracket:  "'['",
	RBracket:  "']'",

	Var:      "'var'",
	Function: "'função'",
	Return:   "'retorne'",
	If:       "'se'",
	Else:     "'senão'",
	While:    "'enquanto'",
	For:      "'para'",
	In:       "'em'",
	Break:    "'pare'",
	Continue: "'continue'",
	True:     "'verdadeiro'",
	False:    "'falso'",
	Null:     "'nulo'",
	And:      "'e'",
	Or:       "'ou'",
	Not:      "'não'",
}

func (t Type) String() string {
	if name, ok := names[t]; ok {
		return name
	}
	return fmt.Sprintf("Type(%d)", int(t))
}

// IsKeyword diz se o tipo é uma palavra reservada. Depende de as
// palavras-chave estarem juntas na lista de constantes, de Var a Not.
func (t Type) IsKeyword() bool {
	return Var <= t && t <= Not
}

// keywords liga cada palavra reservada ao seu tipo. As formas sem acento
// são sinônimos, para quem não tem acentos à mão no teclado.
var keywords = map[string]Type{
	"var":        Var,
	"função":     Function,
	"funcao":     Function,
	"retorne":    Return,
	"se":         If,
	"senão":      Else,
	"senao":      Else,
	"enquanto":   While,
	"para":       For,
	"em":         In,
	"pare":       Break,
	"continue":   Continue,
	"verdadeiro": True,
	"falso":      False,
	"nulo":       Null,
	"e":          And,
	"ou":         Or,
	"não":        Not,
	"nao":        Not,
}

// LookupIdent devolve o tipo da palavra-chave ou Ident, se a palavra não
// for reservada.
func LookupIdent(word string) Type {
	if t, ok := keywords[word]; ok {
		return t
	}
	return Ident
}

// Position indica onde um token começa no código-fonte. Linha e coluna
// começam em 1. A coluna conta caracteres (runes), não bytes, para que
// "função" ocupe 6 colunas, como aparece no editor.
type Position struct {
	Line   int
	Column int
}

func (p Position) String() string {
	return fmt.Sprintf("linha %d, coluna %d", p.Line, p.Column)
}

// Token é uma unidade léxica com o seu texto e a sua posição.
type Token struct {
	Type Type
	// Literal guarda o texto do token. Em textos, já sem as aspas e com os
	// escapes resolvidos. Em tokens Illegal, a mensagem de erro. Em um ';'
	// inserido pelo lexer, "\n" (quebra de linha) ou "" (fim do arquivo).
	Literal string
	Pos     Position
}
