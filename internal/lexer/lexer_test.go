package lexer

import (
	"fmt"
	"strings"
	"testing"

	"github.com/DevMacielJr/caju/internal/token"
)

// collect lê todos os tokens até o EOF, inclusive.
func collect(input string) []token.Token {
	l := New(input)
	var tokens []token.Token
	for {
		tok := l.NextToken()
		tokens = append(tokens, tok)
		if tok.Type == token.EOF {
			return tokens
		}
	}
}

// types resume os tokens aos seus tipos, para comparações curtas.
func types(tokens []token.Token) []token.Type {
	result := make([]token.Type, len(tokens))
	for i, tok := range tokens {
		result[i] = tok.Type
	}
	return result
}

func equalTypes(a, b []token.Type) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestProgram(t *testing.T) {
	input := `var nome = "Ana"
função dobro(x) {
    retorne x * 2 # comentário
}
se dobro(21) >= 42 e não falso { escreva(nome) } senão { escreva(nulo) }
var d = {"a": [1, 2.5]}
para i em intervalo(0, 10) { continue }
enquanto verdadeiro { pare }
var r = 7 // 2 + 7 / 2 - 7 % 2
var c = 1 == 1 ou 1 != 2 ou 1 < 2 ou 1 <= 2 ou 1 > 2
`
	want := []struct {
		typ     token.Type
		literal string
	}{
		{token.Var, "var"}, {token.Ident, "nome"}, {token.Assign, "="}, {token.String, "Ana"},
		{token.Semicolon, "\n"},

		{token.Function, "função"}, {token.Ident, "dobro"}, {token.LParen, "("},
		{token.Ident, "x"}, {token.RParen, ")"}, {token.LBrace, "{"},
		{token.Return, "retorne"}, {token.Ident, "x"}, {token.Star, "*"}, {token.Int, "2"},
		{token.Semicolon, "\n"},
		{token.RBrace, "}"}, {token.Semicolon, "\n"},

		{token.If, "se"}, {token.Ident, "dobro"}, {token.LParen, "("}, {token.Int, "21"},
		{token.RParen, ")"}, {token.GreaterEq, ">="}, {token.Int, "42"}, {token.And, "e"},
		{token.Not, "não"}, {token.False, "falso"}, {token.LBrace, "{"},
		{token.Ident, "escreva"}, {token.LParen, "("}, {token.Ident, "nome"},
		{token.RParen, ")"}, {token.RBrace, "}"}, {token.Else, "senão"}, {token.LBrace, "{"},
		{token.Ident, "escreva"}, {token.LParen, "("}, {token.Null, "nulo"},
		{token.RParen, ")"}, {token.RBrace, "}"}, {token.Semicolon, "\n"},

		{token.Var, "var"}, {token.Ident, "d"}, {token.Assign, "="}, {token.LBrace, "{"},
		{token.String, "a"}, {token.Colon, ":"}, {token.LBracket, "["}, {token.Int, "1"},
		{token.Comma, ","}, {token.Float, "2.5"}, {token.RBracket, "]"},
		{token.RBrace, "}"}, {token.Semicolon, "\n"},

		{token.For, "para"}, {token.Ident, "i"}, {token.In, "em"}, {token.Ident, "intervalo"},
		{token.LParen, "("}, {token.Int, "0"}, {token.Comma, ","}, {token.Int, "10"},
		{token.RParen, ")"}, {token.LBrace, "{"}, {token.Continue, "continue"},
		{token.RBrace, "}"}, {token.Semicolon, "\n"},

		{token.While, "enquanto"}, {token.True, "verdadeiro"}, {token.LBrace, "{"},
		{token.Break, "pare"}, {token.RBrace, "}"}, {token.Semicolon, "\n"},

		{token.Var, "var"}, {token.Ident, "r"}, {token.Assign, "="}, {token.Int, "7"},
		{token.DoubleSlash, "//"}, {token.Int, "2"}, {token.Plus, "+"}, {token.Int, "7"},
		{token.Slash, "/"}, {token.Int, "2"}, {token.Minus, "-"}, {token.Int, "7"},
		{token.Percent, "%"}, {token.Int, "2"}, {token.Semicolon, "\n"},

		{token.Var, "var"}, {token.Ident, "c"}, {token.Assign, "="},
		{token.Int, "1"}, {token.Equal, "=="}, {token.Int, "1"}, {token.Or, "ou"},
		{token.Int, "1"}, {token.NotEqual, "!="}, {token.Int, "2"}, {token.Or, "ou"},
		{token.Int, "1"}, {token.Less, "<"}, {token.Int, "2"}, {token.Or, "ou"},
		{token.Int, "1"}, {token.LessEq, "<="}, {token.Int, "2"}, {token.Or, "ou"},
		{token.Int, "1"}, {token.Greater, ">"}, {token.Int, "2"}, {token.Semicolon, "\n"},

		{token.EOF, ""},
	}

	got := collect(input)
	if len(got) != len(want) {
		t.Fatalf("esperava %d tokens, recebeu %d:\n%v", len(want), len(got), types(got))
	}
	for i, w := range want {
		if got[i].Type != w.typ || got[i].Literal != w.literal {
			t.Errorf("token %d: esperava %v %q, recebeu %v %q (%v)",
				i, w.typ, w.literal, got[i].Type, got[i].Literal, got[i].Pos)
		}
	}
}

func TestPositions(t *testing.T) {
	// A coluna conta caracteres: "função" tem 6, embora ocupe 8 bytes
	input := "função f()\n\tx = \"ação\" + y\n"
	want := []struct {
		typ          token.Type
		line, column int
	}{
		{token.Function, 1, 1},
		{token.Ident, 1, 8},
		{token.LParen, 1, 9},
		{token.RParen, 1, 10},
		{token.Semicolon, 1, 11}, // a própria quebra de linha
		{token.Ident, 2, 2},      // a tabulação conta como uma coluna
		{token.Assign, 2, 4},
		{token.String, 2, 6},
		{token.Plus, 2, 13},
		{token.Ident, 2, 15},
		{token.Semicolon, 2, 16},
		{token.EOF, 3, 1},
	}

	got := collect(input)
	if len(got) != len(want) {
		t.Fatalf("esperava %d tokens, recebeu %d: %v", len(want), len(got), types(got))
	}
	for i, w := range want {
		pos := token.Position{Line: w.line, Column: w.column}
		if got[i].Type != w.typ || got[i].Pos != pos {
			t.Errorf("token %d: esperava %v em %v, recebeu %v em %v",
				i, w.typ, pos, got[i].Type, got[i].Pos)
		}
	}
}

func TestSemicolonInsertion(t *testing.T) {
	const (
		semi   = token.Semicolon
		ident  = token.Ident
		eof    = token.EOF
		intTok = token.Int
	)
	tests := []struct {
		name  string
		input string
		want  []token.Type
	}{
		{"fim do arquivo encerra o comando", "x", []token.Type{ident, semi, eof}},
		{"linhas em branco não geram ';'", "\n\nx\n\n\n", []token.Type{ident, semi, eof}},
		{"operador no fim continua a linha", "x +\ny",
			[]token.Type{ident, token.Plus, ident, semi, eof}},
		{"';' explícito", "x; y", []token.Type{ident, semi, ident, semi, eof}},
		{"';' explícito no fim não duplica", "x;\n", []token.Type{ident, semi, eof}},
		{"comentário no fim da linha", "x # oi\ny",
			[]token.Type{ident, semi, ident, semi, eof}},
		{"retorne sozinho encerra", "retorne\n", []token.Type{token.Return, semi, eof}},
		{"parênteses ignoram quebras", "f(\n1,\n2\n)\n",
			[]token.Type{ident, token.LParen, intTok, token.Comma, intTok, token.RParen, semi, eof}},
		{"colchetes ignoram quebras", "[\n1\n]",
			[]token.Type{token.LBracket, intTok, token.RBracket, semi, eof}},
		{"chaves não ignoram quebras", "{\nx\n}",
			[]token.Type{token.LBrace, ident, semi, token.RBrace, semi, eof}},
		{"bloco dentro de parênteses volta a encerrar comandos",
			"f(função() {\nx\ny\n})\n",
			[]token.Type{ident, token.LParen, token.Function, token.LParen, token.RParen,
				token.LBrace, ident, semi, ident, semi, token.RBrace, token.RParen, semi, eof}},
		{"fechamento sem abertura não quebra o lexer", ")\nx",
			[]token.Type{token.RParen, semi, ident, semi, eof}},
		{"fim de linha do Windows", "x\r\ny\r\n",
			[]token.Type{ident, semi, ident, semi, eof}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := types(collect(tt.input))
			if !equalTypes(got, tt.want) {
				t.Errorf("esperava %v,\nrecebeu  %v", tt.want, got)
			}
		})
	}
}

func TestStrings(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{`""`, ""},
		{`"olá, mundo"`, "olá, mundo"},
		{`"linha\nnova"`, "linha\nnova"},
		{`"a\tb\rc"`, "a\tb\rc"},
		{`"ele disse \"oi\""`, `ele disse "oi"`},
		{`"C:\\pasta"`, `C:\pasta`},
		{`"# não é comentário"`, "# não é comentário"},
		{`"🍎 e caju"`, "🍎 e caju"},
	}
	for _, tt := range tests {
		tok := New(tt.input).NextToken()
		if tok.Type != token.String || tok.Literal != tt.want {
			t.Errorf("%s: esperava texto %q, recebeu %v %q", tt.input, tt.want, tok.Type, tok.Literal)
		}
	}
}

func TestNumbers(t *testing.T) {
	tests := []struct {
		input string
		want  []token.Token
	}{
		{"0", []token.Token{{Type: token.Int, Literal: "0"}}},
		{"1234567890", []token.Token{{Type: token.Int, Literal: "1234567890"}}},
		{"3.14", []token.Token{{Type: token.Float, Literal: "3.14"}}},
		{"0.5", []token.Token{{Type: token.Float, Literal: "0.5"}}},
		// "-" é um operador separado; o parser monta o número negativo
		{"-7", []token.Token{{Type: token.Minus, Literal: "-"}, {Type: token.Int, Literal: "7"}}},
	}
	for _, tt := range tests {
		l := New(tt.input)
		for _, want := range tt.want {
			tok := l.NextToken()
			if tok.Type != want.Type || tok.Literal != want.Literal {
				t.Errorf("%s: esperava %v %q, recebeu %v %q",
					tt.input, want.Type, want.Literal, tok.Type, tok.Literal)
			}
		}
	}
}

func TestKeywords(t *testing.T) {
	tests := []struct {
		word string
		want token.Type
	}{
		{"função", token.Function},
		{"funcao", token.Function},
		{"senão", token.Else},
		{"senao", token.Else},
		{"não", token.Not},
		{"nao", token.Not},
		{"verdadeiro", token.True},
		{"e", token.And},
		{"ou", token.Or},
		// Maiúsculas importam: só a forma minúscula é reservada
		{"Se", token.Ident},
		{"funções", token.Ident},
		{"seguir", token.Ident},
		{"ação", token.Ident},
		{"_tmp2", token.Ident},
	}
	for _, tt := range tests {
		tok := New(tt.word).NextToken()
		if tok.Type != tt.want || tok.Literal != tt.word {
			t.Errorf("%s: esperava %v, recebeu %v %q", tt.word, tt.want, tok.Type, tok.Literal)
		}
	}
}

func TestErrors(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		message string
		line    int
		column  int
	}{
		{"texto sem fechamento", `x = "abc`, "texto sem aspas de fechamento", 1, 5},
		{"texto quebrado na linha", "\"abc\ndef\"", "texto sem aspas de fechamento", 1, 1},
		{"escape inválido", `"a\qb"`, `sequência de escape inválida: \q`, 1, 3},
		{"número colado em letras", "12abc", "número inválido: 12abc", 1, 1},
		{"exclamação sozinha", "!x", "Para negar, use 'não'", 1, 1},
		{"e comercial", "a && b", "Use 'e' ou 'ou'", 1, 3},
		{"aspas simples", "'oi'", "Textos usam aspas duplas", 1, 1},
		{"caractere desconhecido", "x @ y", "caractere inesperado '@'", 1, 3},
		{"ponto solto", "3.", "caractere inesperado '.'", 1, 2},
		{"acento solto (NFD)", "fun\u0303", "acento solto (U+0303)", 1, 4},
		{"UTF-8 inválido", "x \xff", "UTF-8 válido", 1, 3},
		{"UTF-8 inválido em texto", "\"a\xffb\"", "UTF-8 válido", 1, 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, tok := range collect(tt.input) {
				if tok.Type != token.Illegal {
					continue
				}
				pos := token.Position{Line: tt.line, Column: tt.column}
				if !strings.Contains(tok.Literal, tt.message) || tok.Pos != pos {
					t.Errorf("esperava erro com %q em %v, recebeu %q em %v",
						tt.message, pos, tok.Literal, tok.Pos)
				}
				return
			}
			t.Errorf("esperava um token inválido com %q", tt.message)
		})
	}
}

// Depois de um erro, o lexer continua do ponto seguinte. Assim, o parser
// pode relatar vários erros de uma vez.
func TestContinuesAfterError(t *testing.T) {
	got := types(collect("x @ y\n\"abc\nz"))
	want := []token.Type{
		token.Ident, token.Illegal, token.Ident, token.Semicolon,
		token.Illegal, token.Semicolon, token.Ident, token.Semicolon, token.EOF,
	}
	if !equalTypes(got, want) {
		t.Errorf("esperava %v,\nrecebeu  %v", want, got)
	}
}

// Um escape inválido descarta o resto do texto, inclusive aspas escapadas,
// e o lexer recomeça depois das aspas de fechamento.
func TestResumesAfterInvalidEscape(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []token.Type
	}{
		{"aspas escapadas depois do erro", `"a\q\"b" x`,
			[]token.Type{token.Illegal, token.Ident, token.Semicolon, token.EOF}},
		{"texto termina na linha", "\"a\\q\nx",
			[]token.Type{token.Illegal, token.Semicolon, token.Ident, token.Semicolon, token.EOF}},
		{"barra no fim do arquivo", `"a\`,
			[]token.Type{token.Illegal, token.Semicolon, token.EOF}},
		{"barra antes da quebra de linha", "\"a\\q\\\nx",
			[]token.Type{token.Illegal, token.Semicolon, token.Ident, token.Semicolon, token.EOF}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := types(collect(tt.input))
			if !equalTypes(got, tt.want) {
				t.Errorf("esperava %v,\nrecebeu  %v", tt.want, got)
			}
		})
	}
}

func TestEOFRepeats(t *testing.T) {
	l := New("")
	for range 3 {
		if tok := l.NextToken(); tok.Type != token.EOF {
			t.Fatalf("esperava EOF, recebeu %v", tok.Type)
		}
	}
}

func TestBOMIsIgnored(t *testing.T) {
	tok := New("\uFEFFvar").NextToken()
	if tok.Type != token.Var || tok.Pos.Column != 1 {
		t.Errorf("esperava 'var' na coluna 1, recebeu %v na coluna %d", tok.Type, tok.Pos.Column)
	}
}

// Exemplos como este aparecem na documentação (go doc) e também são testes:
// o go test compara a saída com o comentário "Output".
func Example() {
	l := New("se x >= 10 {\n    escreva(\"ok\")\n}")
	for tok := l.NextToken(); tok.Type != token.EOF; tok = l.NextToken() {
		fmt.Printf("%-8v %-22v %q\n", tok.Pos.Line, tok.Type, tok.Literal)
	}
	// Output:
	// 1        'se'                   "se"
	// 1        nome                   "x"
	// 1        '>='                   ">="
	// 1        número inteiro         "10"
	// 1        '{'                    "{"
	// 2        nome                   "escreva"
	// 2        '('                    "("
	// 2        texto                  "ok"
	// 2        ')'                    ")"
	// 2        ';' ou fim de linha    "\n"
	// 3        '}'                    "}"
	// 3        ';' ou fim de linha    ""
}

// NewAt continua a numeração de linhas a partir de outra linha, como no REPL.
func TestNewAt(t *testing.T) {
	l := NewAt("x\n  y", 10)
	want := []token.Position{{Line: 10, Column: 1}, {Line: 10, Column: 2}, {Line: 11, Column: 3}}
	for i, w := range want {
		if tok := l.NextToken(); tok.Pos != w {
			t.Errorf("token %d (%q) em %v, esperava %v", i, tok.Literal, tok.Pos, w)
		}
	}
}
