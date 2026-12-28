package token

import "testing"

// Todo tipo declarado precisa de um nome para as mensagens de erro.
// O laço vai de Illegal ao último tipo, Not; um tipo novo depois de Not
// deve atualizar este teste.
func TestEveryTypeHasName(t *testing.T) {
	for typ := Illegal; typ <= Not; typ++ {
		if _, ok := names[typ]; !ok {
			t.Errorf("o tipo %d não tem nome em names", int(typ))
		}
	}
	if got := Type(999).String(); got != "Type(999)" {
		t.Errorf("tipo desconhecido: esperava Type(999), recebeu %q", got)
	}
}

func TestLookupIdent(t *testing.T) {
	if got := LookupIdent("enquanto"); got != While {
		t.Errorf("enquanto: esperava %v, recebeu %v", While, got)
	}
	if got := LookupIdent("enquanto2"); got != Ident {
		t.Errorf("enquanto2: esperava %v, recebeu %v", Ident, got)
	}
}

// Toda palavra da tabela keywords deve ser reconhecida por IsKeyword, e
// nenhum outro tipo.
func TestIsKeyword(t *testing.T) {
	isKeywordType := map[Type]bool{}
	for _, typ := range keywords {
		isKeywordType[typ] = true
	}
	for typ := Illegal; typ <= Not; typ++ {
		if typ.IsKeyword() != isKeywordType[typ] {
			t.Errorf("%v: IsKeyword() = %v", typ, typ.IsKeyword())
		}
	}
}

func TestPositionString(t *testing.T) {
	got := Position{Line: 3, Column: 12}.String()
	if got != "linha 3, coluna 12" {
		t.Errorf("recebeu %q", got)
	}
}
