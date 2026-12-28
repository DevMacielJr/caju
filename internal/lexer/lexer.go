// Pacote lexer transforma o código-fonte em uma sequência de tokens.
//
// O lexer lê o texto caractere por caractere (rune por rune, já que o código
// é UTF-8) e agrupa os caracteres em tokens: números, textos, nomes,
// palavras-chave e operadores. Ele não sabe nada de gramática. Quem decide se
// a sequência faz sentido é o parser.
package lexer

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/DevMacielJr/caju/internal/token"
)

// eof é devolvido por peek quando o texto acabou. -1 não é um rune válido,
// então não se confunde com nenhum caractere.
const eof rune = -1

// Lexer guarda o estado da leitura. Use New e chame NextToken até receber
// um token EOF. Depois do EOF, NextToken continua devolvendo EOF.
type Lexer struct {
	input string
	// offset é a posição em bytes do próximo caractere a ler
	offset int
	// line e column são a posição do próximo caractere, a partir de 1
	line   int
	column int

	// last é o tipo do último token emitido. Decide se uma quebra de linha
	// vira ';' (veja insertsSemicolon).
	last token.Type
	// brackets é a pilha de '(', '[' e '{' abertos. Dentro de '(' e '[', as
	// quebras de linha não encerram comandos.
	brackets []token.Type
}

// New cria um lexer para o código-fonte. Um BOM UTF-8 no início, que alguns
// editores do Windows gravam, é ignorado.
func New(input string) *Lexer {
	input = strings.TrimPrefix(input, "\uFEFF")
	// last começa como Semicolon: uma linha em branco no início não deve
	// gerar ';'
	return &Lexer{input: input, line: 1, column: 1, last: token.Semicolon}
}

// NewAt cria um lexer cuja primeira linha é firstLine, e não 1. O REPL usa
// isso: cada entrada continua a numeração das anteriores, então um erro numa
// função digitada antes aponta para a linha em que ela foi escrita.
func NewAt(input string, firstLine int) *Lexer {
	l := New(input)
	l.line = firstLine
	return l
}

// NextToken lê e devolve o próximo token.
func (l *Lexer) NextToken() token.Token {
	tok := l.scan()
	l.last = tok.Type
	return tok
}

func (l *Lexer) scan() token.Token {
	// Espaços, tabulações e \r (de arquivos com fim de linha do Windows)
	// só separam tokens. Comentários vão até o fim da linha, sem incluí-la.
skip:
	for {
		switch l.peek() {
		case ' ', '\t', '\r':
			l.advance()
		case '#':
			for l.peek() != '\n' && l.peek() != eof {
				l.advance()
			}
		default:
			break skip
		}
	}

	pos := l.pos()
	r := l.peek()

	switch {
	case r == eof:
		// O fim do arquivo também encerra o último comando. O Literal vazio
		// distingue este ';' do de uma quebra de linha, que tem "\n".
		if l.insertsSemicolon() {
			return token.Token{Type: token.Semicolon, Literal: "", Pos: pos}
		}
		return token.Token{Type: token.EOF, Pos: pos}
	case r == '\n':
		l.advance()
		if l.insertsSemicolon() {
			return token.Token{Type: token.Semicolon, Literal: "\n", Pos: pos}
		}
		// Uma quebra de linha que não encerra um comando é só um espaço
		return l.scan()
	case isLetter(r):
		return l.scanWord(pos)
	case isDigit(r):
		return l.scanNumber(pos)
	case r == '"':
		return l.scanString(pos)
	}

	return l.scanOperator(pos)
}

// insertsSemicolon diz se uma quebra de linha deve encerrar o comando.
// A regra é a mesma do Go: a linha termina um comando se o último token
// pode ser o fim de um. Assim, "x = 1 +" continua na linha seguinte, mas
// "x = 1" não. Dentro de '(' ou '[', a quebra de linha nunca encerra um
// comando, como em Python, o que permite listas e chamadas em várias linhas.
func (l *Lexer) insertsSemicolon() bool {
	if n := len(l.brackets); n > 0 && l.brackets[n-1] != token.LBrace {
		return false
	}
	switch l.last {
	case token.Ident, token.Int, token.Float, token.String,
		token.True, token.False, token.Null,
		token.Return, token.Break, token.Continue,
		token.RParen, token.RBracket, token.RBrace,
		// Depois de um erro, como um texto sem fechamento, a quebra de linha
		// também encerra o comando. Assim, o parser recomeça na linha seguinte.
		token.Illegal:
		return true
	default:
		return false
	}
}

func (l *Lexer) scanWord(pos token.Position) token.Token {
	start := l.offset
	for isLetter(l.peek()) || isDigit(l.peek()) {
		l.advance()
	}
	word := l.input[start:l.offset]
	return token.Token{Type: token.LookupIdent(word), Literal: word, Pos: pos}
}

func (l *Lexer) scanNumber(pos token.Position) token.Token {
	start := l.offset
	typ := token.Int
	l.skipDigits()
	// Só é decimal se houver um dígito depois do ponto: "3.14" sim, "3." não
	if l.peek() == '.' && isDigit(l.peekAt(1)) {
		typ = token.Float
		l.advance()
		l.skipDigits()
	}
	text := l.input[start:l.offset]

	// "12abc" provavelmente é um engano, e não o número 12 seguido do nome abc
	if isLetter(l.peek()) {
		for isLetter(l.peek()) || isDigit(l.peek()) {
			l.advance()
		}
		return l.illegal(pos, "número inválido: "+l.input[start:l.offset])
	}
	return token.Token{Type: typ, Literal: text, Pos: pos}
}

func (l *Lexer) skipDigits() {
	for isDigit(l.peek()) {
		l.advance()
	}
}

func (l *Lexer) scanString(pos token.Position) token.Token {
	l.advance() // aspas de abertura
	var b strings.Builder
	for {
		r := l.peek()
		switch r {
		case '"':
			l.advance()
			return token.Token{Type: token.String, Literal: b.String(), Pos: pos}
		case '\n', eof:
			// Não consome a quebra de linha, que ainda pode encerrar o comando
			return l.illegal(pos, "texto sem aspas de fechamento")
		case '\\':
			escPos := l.pos()
			l.advance()
			esc := l.peek()
			value, ok := escapes[esc]
			if !ok {
				l.skipRestOfString()
				return l.illegal(escPos, "sequência de escape inválida: \\"+escapeText(esc)+
					`. Use \n, \t, \r, \" ou \\`)
			}
			l.advance()
			b.WriteRune(value)
		default:
			if l.invalidUTF8() {
				errPos := l.pos()
				l.skipRestOfString()
				return l.illegal(errPos, invalidUTF8Msg)
			}
			l.advance()
			b.WriteRune(r)
		}
	}
}

const invalidUTF8Msg = "o arquivo não está em UTF-8 válido"

var escapes = map[rune]rune{
	'n':  '\n',
	't':  '\t',
	'r':  '\r',
	'"':  '"',
	'\\': '\\',
}

func escapeText(r rune) string {
	if r == eof || r == '\n' {
		return ""
	}
	return string(r)
}

// skipRestOfString pula o resto de um texto com erro, para que o lexer
// recomece depois dele, e não no meio.
func (l *Lexer) skipRestOfString() {
	for {
		switch l.peek() {
		case '"':
			l.advance()
			return
		case '\n', eof:
			return
		case '\\':
			l.advance()
			if l.peek() != '\n' && l.peek() != eof {
				l.advance()
			}
		default:
			l.advance()
		}
	}
}

// twoChar traz os operadores de dois caracteres, que têm prioridade sobre
// os de um: "<=" é um token, e não '<' seguido de '='.
var twoChar = map[string]token.Type{
	"==": token.Equal,
	"!=": token.NotEqual,
	"<=": token.LessEq,
	">=": token.GreaterEq,
	"//": token.DoubleSlash,
}

var oneChar = map[rune]token.Type{
	'=': token.Assign,
	'+': token.Plus,
	'-': token.Minus,
	'*': token.Star,
	'/': token.Slash,
	'%': token.Percent,
	'<': token.Less,
	'>': token.Greater,
	',': token.Comma,
	':': token.Colon,
	';': token.Semicolon,
	'(': token.LParen,
	')': token.RParen,
	'{': token.LBrace,
	'}': token.RBrace,
	'[': token.LBracket,
	']': token.RBracket,
}

func (l *Lexer) scanOperator(pos token.Position) token.Token {
	r := l.peek()
	if next := l.peekAt(1); next != eof {
		text := string(r) + string(next)
		if typ, ok := twoChar[text]; ok {
			l.advance()
			l.advance()
			return token.Token{Type: typ, Literal: text, Pos: pos}
		}
	}

	if typ, ok := oneChar[r]; ok {
		l.advance()
		l.trackBracket(typ)
		return token.Token{Type: typ, Literal: string(r), Pos: pos}
	}

	if l.invalidUTF8() {
		l.advance()
		return l.illegal(pos, invalidUTF8Msg)
	}
	l.advance()
	switch {
	case r == '!':
		return l.illegal(pos, "caractere inesperado '!'. Para negar, use 'não'")
	case r == '&' || r == '|':
		return l.illegal(pos, "caractere inesperado '"+string(r)+"'. Use 'e' ou 'ou'")
	case r == '\'':
		return l.illegal(pos, "caractere inesperado \"'\". Textos usam aspas duplas")
	case unicode.IsMark(r):
		return l.illegal(pos, fmt.Sprintf("acento solto (U+%04X). "+
			"Salve o arquivo com acentos compostos, no formato NFC", r))
	default:
		return l.illegal(pos, "caractere inesperado '"+string(r)+"'")
	}
}

// trackBracket atualiza a pilha usada por insertsSemicolon. Um fechamento
// sem abertura é ignorado aqui: o parser vai apontar o erro.
func (l *Lexer) trackBracket(typ token.Type) {
	switch typ {
	case token.LParen, token.LBracket, token.LBrace:
		l.brackets = append(l.brackets, typ)
	case token.RParen, token.RBracket, token.RBrace:
		if n := len(l.brackets); n > 0 {
			l.brackets = l.brackets[:n-1]
		}
	default:
	}
}

func (l *Lexer) illegal(pos token.Position, msg string) token.Token {
	return token.Token{Type: token.Illegal, Literal: msg, Pos: pos}
}

// peek devolve o próximo caractere sem consumi-lo.
func (l *Lexer) peek() rune {
	return l.peekAt(0)
}

// peekAt devolve o caractere n posições à frente, sem consumir nada.
func (l *Lexer) peekAt(n int) rune {
	offset := l.offset
	for {
		if offset >= len(l.input) {
			return eof
		}
		r, size := utf8.DecodeRuneInString(l.input[offset:])
		if n == 0 {
			return r
		}
		offset += size
		n--
	}
}

// invalidUTF8 diz se o próximo byte não começa um caractere UTF-8 válido.
// O Go decodifica bytes inválidos como utf8.RuneError com tamanho 1; um
// U+FFFD escrito de propósito ocupa 3 bytes.
func (l *Lexer) invalidUTF8() bool {
	r, size := utf8.DecodeRuneInString(l.input[l.offset:])
	return r == utf8.RuneError && size == 1
}

// advance consome um caractere e atualiza a linha e a coluna.
func (l *Lexer) advance() {
	if l.offset >= len(l.input) {
		return
	}
	r, size := utf8.DecodeRuneInString(l.input[l.offset:])
	l.offset += size
	if r == '\n' {
		l.line++
		l.column = 1
	} else {
		l.column++
	}
}

func (l *Lexer) pos() token.Position {
	return token.Position{Line: l.line, Column: l.column}
}

// isLetter aceita letras de qualquer alfabeto, inclusive acentuadas, e '_'.
func isLetter(r rune) bool {
	return r == '_' || unicode.IsLetter(r)
}

// isDigit aceita só 0 a 9. unicode.IsDigit também aceitaria dígitos de
// outros sistemas, como '٣', que strconv não converte.
func isDigit(r rune) bool {
	return '0' <= r && r <= '9'
}
