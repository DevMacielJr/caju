package evaluator

import (
	"fmt"
	"strings"
	"testing"
)

// errorCase é um programa que deve falhar. want é "linha:coluna: início da
// mensagem".
type errorCase struct {
	name, input, want string
}

func expectErrors(t *testing.T, tests []errorCase) {
	t.Helper()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := run(t, tt.input)
			re, ok := err.(*RuntimeError)
			if !ok {
				t.Fatalf("esperava o erro %q, recebeu %v", tt.want, err)
			}
			got := fmt.Sprintf("%d:%d: %s", re.Pos.Line, re.Pos.Column, re.Msg)
			if !strings.HasPrefix(got, tt.want) {
				t.Errorf("\nesperava %s\nrecebeu  %s", tt.want, got)
			}
		})
	}
}

func TestLists(t *testing.T) {
	tests := []struct{ input, want string }{
		{"[]", "[]"},
		{"[1, 2.5, \"a\", verdadeiro, nulo]", `[1, 2.5, "a", verdadeiro, nulo]`},
		{"[1 + 1, [2 * 3]]", "[2, [6]]"},
		{"[10, 20, 30][0]", "10"},
		{"[10, 20, 30][2]", "30"},
		{"[10, 20, 30][-1]", "30"},
		{"[10, 20, 30][-3]", "10"},
		{"var l = [[1, 2], [3, 4]]\nl[1][0]", "3"},
		{"var l = [1, 2, 3]\nl[1] = 20\nl", "[1, 20, 3]"},
		{"var l = [1, 2, 3]\nl[-1] = 30\nl", "[1, 2, 30]"},
		{"var l = [[0]]\nl[0][0] = 5\nl", "[[5]]"},
		{"var i = 0\nvar l = [7, 8]\nl[i + 1]", "8"},
		// Listas são passadas por referência
		{"var a = [1]\nvar b = a\nb[0] = 9\na", "[9]"},
		{"var a = [1]\nfunção mude(l) { l[0] = 2 }\nmude(a)\na", "[2]"},
		{"[1, [2, 3]] == [1, [2, 3]]", "verdadeiro"},
		{"[1, 2] == [1, 2.0]", "verdadeiro"},
		{"[1, 2] != [2, 1]", "verdadeiro"},
		{"[] == nulo", "falso"},
	}
	for _, tt := range tests {
		expectValue(t, tt.input, tt.want)
	}
}

func TestStringIndex(t *testing.T) {
	tests := []struct{ input, want string }{
		{`"abc"[0]`, `"a"`},
		{`"abc"[-1]`, `"c"`},
		// O índice conta caracteres, e não bytes
		{`"ação"[1]`, `"ç"`},
		{`"ação"[3]`, `"o"`},
	}
	for _, tt := range tests {
		expectValue(t, tt.input, tt.want)
	}
}

func TestDicts(t *testing.T) {
	tests := []struct{ input, want string }{
		{"var d = {}\nd", "{}"},
		{`var d = {"a": 1, "b": 2}` + "\nd", `{"a": 1, "b": 2}`},
		{`var d = {"a": 1, "b": 2}` + "\nd[\"b\"]", "2"},
		{"var d = {1: \"um\", verdadeiro: \"sim\"}\nd[1] + d[verdadeiro]", `"umsim"`},
		// Chaves de tipos diferentes não se misturam
		{`var d = {1: "inteiro", "1": "texto"}` + "\nd[1]", `"inteiro"`},
		// Uma chave repetida fica com o último valor, na primeira posição
		{`var d = {"a": 1, "b": 2, "a": 3}` + "\nd", `{"a": 3, "b": 2}`},
		{`var d = {"a": 1}` + "\nd[\"b\"] = 2\nd[\"a\"] = 10\nd", `{"a": 10, "b": 2}`},
		// Pares em várias linhas, com vírgula no fim
		{"var d = {\n  \"x\": 1,\n  \"y\": [2, 3],\n}\nd[\"y\"][1]", "3"},
		{`var d = {"l": []}` + "\nadicione(d[\"l\"], 1)\nd", `{"l": [1]}`},
		// Entre parênteses: um { no começo do comando abre um bloco
		{`({"a": 1, "b": 2} == {"b": 2, "a": 1})`, "verdadeiro"},
		{`var igual = {"a": 1} == {"a": 2}` + "\nigual", "falso"},
		{`var a = {}` + "\nvar b = a\nb[\"x\"] = 1\na", `{"x": 1}`},
	}
	for _, tt := range tests {
		expectValue(t, tt.input, tt.want)
	}
}

func TestCollectionErrors(t *testing.T) {
	expectErrors(t, []errorCase{
		{"índice além do fim", "[1, 2][2]",
			"1:7: índice 2 fora dos limites: o tamanho é 2, então os índices vão de 0 a 1 (ou de -2 a -1)"},
		{"índice negativo demais", "[1, 2][-3]", "1:7: índice -3 fora dos limites"},
		{"lista vazia", "[][0]", "1:3: índice 0 fora dos limites: a coleção está vazia"},
		{"texto vazio", `""[0]`, "1:3: índice 0 fora dos limites: a coleção está vazia"},
		{"índice decimal", "[1][0.0]", "1:5: o índice deve ser um inteiro, mas é decimal (0.0)"},
		{"índice texto", `[1]["0"]`, `1:5: o índice deve ser um inteiro, mas é texto ("0")`},
		{"índice de inteiro", "5[0]", "1:2: não é possível acessar um índice de inteiro (5)"},
		{"índice de nulo", "nulo[0]", "1:5: não é possível acessar um índice de nulo"},
		{"chave que não existe", `var d = {"a": 1}` + "\nd[\"b\"]",
			`2:2: a chave "b" não existe no dicionário. Use contém(dicionário, chave) para conferir antes`},
		{"chave decimal", "var d = {1.5: 1}", "1:10: decimal (1.5) não pode ser chave de dicionário"},
		{"chave lista no literal", "var d = {[1]: 2}", "1:10: lista ([1]) não pode ser chave"},
		{"chave lista no acesso", "var d = {}\nd[[1]]", "2:3: lista ([1]) não pode ser chave"},
		{"chave lista na atribuição", "var d = {}\nd[[1]] = 2", "2:3: lista ([1]) não pode ser chave"},
		{"erro dentro do literal", "[1, x]", "1:5: a variável 'x' não foi declarada"},
		{"erro na chave", "var d = {x: 1}", "1:10: a variável 'x' não foi declarada"},
		{"erro no valor", `var d = {"a": x}`, "1:15: a variável 'x' não foi declarada"},
		{"erro no índice", "[1][x]", "1:5: a variável 'x' não foi declarada"},
		{"erro no que é indexado", "x[0]", "1:1: a variável 'x' não foi declarada"},
		{"erro no valor atribuído", "var l = [1]\nl[0] = x", "2:8: a variável 'x' não foi declarada"},
		{"erro na lista atribuída", "x[0] = 1", "1:1: a variável 'x' não foi declarada"},
		{"erro no índice atribuído", "var l = [1]\nl[x] = 1", "2:3: a variável 'x' não foi declarada"},
		{"atribuir fora dos limites", "var l = [1]\nl[1] = 2", "2:2: índice 1 fora dos limites"},
		{"textos são imutáveis", "var t = \"abc\"\nt[0] = \"x\"",
			"2:2: textos não podem ser alterados. Para mudar um texto, crie outro"},
		{"atribuir a índice de inteiro", "var x = 1\nx[0] = 2",
			"2:2: não é possível atribuir a um índice de inteiro (1)"},
		{"comparar listas com <", "[1] < [2]", "1:5: não é possível comparar lista ([1]) e lista ([2]) com '<'"},
		{"somar listas", "[1] + [2]", "1:5: não é possível somar lista ([1]) e lista ([2])"},
	})
}

func TestFor(t *testing.T) {
	tests := []struct{ input, want string }{
		{"var s = 0\npara x em [1, 2, 3] { s = s + x }\ns", "6"},
		{"var s = 0\npara x em [] { s = s + 1 }\ns", "0"},
		{"var t = \"\"\npara c em \"ação\" { t = c + t }\nt", `"oãça"`},
		{"var t = \"\"\npara k em {\"a\": 1, \"b\": 2} { t = t + k }\nt", `"ab"`},
		{"var s = 0\npara i em intervalo(5) { s = s + i }\ns", "10"},
		// pare e continue
		{"var s = 0\npara x em [1, 2, 3, 4] { se x == 3 { pare }\ns = s + x }\ns", "3"},
		{"var s = 0\npara x em [1, 2, 3, 4] { se x % 2 == 0 { continue }\ns = s + x }\ns", "4"},
		// pare só sai do laço mais interno
		{"var n = 0\npara a em [1, 2] { para b em [1, 2, 3] { se b == 2 { pare }\nn = n + 1 } }\nn", "2"},
		// retorne dentro do para sai da função
		{"função ache(l, v) { para x em l { se x == v { retorne verdadeiro } }\nretorne falso }\n" +
			"[ache([1, 2], 2), ache([1, 2], 3)]", "[verdadeiro, falso]"},
		// A variável do laço só existe dentro dele
		{"var x = \"fora\"\npara x em [1] { }\nx", `"fora"`},
		// A coleção é copiada: adicionar no corpo não muda as voltas
		{"var l = [1, 2]\nvar voltas = 0\npara x em l { adicione(l, x)\nvoltas = voltas + 1 }\n[voltas, l]",
			"[2, [1, 2, 1, 2]]"},
		{"var d = {\"a\": 1, \"b\": 2}\nvar n = 0\npara k em d { se contém(d, \"b\") { remova(d, \"b\") }\nn = n + 1 }\n[n, d]",
			`[2, {"a": 1}]`},
		// Cada volta tem um ambiente novo: cada closure guarda o seu x
		{"var fs = []\npara x em [1, 2, 3] { adicione(fs, função() { retorne x * 10 }) }\n" +
			"[fs[0](), fs[1](), fs[2]()]", "[10, 20, 30]"},
		// Variáveis declaradas no corpo valem só para aquela volta
		{"var s = 0\npara x em [1, 2] { var dobro = x * 2\ns = s + dobro }\ns", "6"},
	}
	for _, tt := range tests {
		expectValue(t, tt.input, tt.want)
	}

	expectErrors(t, []errorCase{
		{"percorrer um inteiro", "para i em 10 { }",
			"1:11: 'para' percorre listas, textos e dicionários, mas o valor é inteiro (10). " +
				"Para contar, use intervalo(), como em: para i em intervalo(10)"},
		{"percorrer nulo", "para i em nulo { }", "1:11: 'para' percorre listas, textos e dicionários, mas o valor é nulo"},
		{"erro na coleção", "para i em x { }", "1:11: a variável 'x' não foi declarada"},
		{"erro no corpo", "para i em [1] { i + \"a\" }", `1:19: não é possível somar inteiro (1) e texto ("a")`},
	})
}

// Uma ordenação completa, como o exemplo que vai para examples/
func TestBubbleSort(t *testing.T) {
	src := `
função ordene(lista) {
    var n = tamanho(lista)
    para i em intervalo(n) {
        para j em intervalo(n - 1 - i) {
            se lista[j] > lista[j + 1] {
                var t = lista[j]
                lista[j] = lista[j + 1]
                lista[j + 1] = t
            }
        }
    }
    retorne lista
}
ordene([5, 3, 8, 1, 9, 2, 7])
`
	expectValue(t, src, "[1, 2, 3, 5, 7, 8, 9]")
}

func TestTextPlusNumberHint(t *testing.T) {
	expectErrors(t, []errorCase{
		{"texto + inteiro", `"idade: " + 20`,
			`1:11: não é possível somar texto ("idade: ") e inteiro (20). ` +
				`Para juntar, converta o número com texto(), como "idade: " + texto(20)`},
		{"decimal + texto", `1.5 + "a"`, `1:5: não é possível somar decimal (1.5) e texto ("a"). Para juntar`},
	})
	// Sem número, não há dica
	_, err := run(t, `"a" + nulo`)
	if err == nil || strings.Contains(err.Error(), "Para juntar") {
		t.Errorf("texto + nulo não deveria ter a dica: %v", err)
	}
}
