package main

import (
	"bytes"
	"flag"
	"os"
	"path"
	"path/filepath"
	"strings"
	"testing"
)

// -update regrava os arquivos .saida com a saída atual:
//
//	go test ./cmd/caju -update
//
// Depois de usar, confira a diferença com git diff antes do commit: o teste
// golden só protege se alguém olhar a saída nova.
var update = flag.Bool("update", false, "regrava os arquivos .saida")

// golden roda um programa .caju e compara a saída com o arquivo .saida ao
// lado dele. Se existir um .entrada, ele é a entrada do programa (o que o
// leia() recebe). A saída comparada é a padrão seguida da de erros.
func golden(t *testing.T, program string, wantCode int) {
	t.Helper()
	base := strings.TrimSuffix(program, ".caju")
	stdin, err := os.ReadFile(base + ".entrada")
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}

	var stdout, stderr bytes.Buffer
	code := run([]string{program}, bytes.NewReader(stdin), &stdout, &stderr)
	if code != wantCode {
		t.Errorf("código de saída %d, esperava %d\n%s", code, wantCode, stderr.String())
	}
	got := stdout.String() + stderr.String()

	goldenFile := base + ".saida"
	if *update {
		if err := os.WriteFile(goldenFile, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(goldenFile)
	if err != nil {
		t.Fatalf("%v (rode go test ./cmd/caju -update para criar)", err)
	}
	if got != string(want) {
		t.Errorf("a saída mudou.\n--- esperava:\n%s\n--- recebeu:\n%s", want, got)
	}
}

// programs lista os .caju de uma pasta. Os caminhos usam '/', também no
// Windows, porque aparecem nas mensagens de erro guardadas nos .saida.
func programs(t *testing.T, dir string) []string {
	t.Helper()
	matches, err := filepath.Glob(filepath.Join(filepath.FromSlash(dir), "*.caju"))
	if err != nil || len(matches) == 0 {
		t.Fatalf("nenhum programa em %s: %v", dir, err)
	}
	for i, m := range matches {
		matches[i] = path.Join(dir, filepath.Base(m))
	}
	return matches
}

// Os exemplos da pasta examples rodam sem erro e escrevem o esperado.
func TestExamples(t *testing.T) {
	for _, program := range programs(t, "../../examples") {
		t.Run(path.Base(program), func(t *testing.T) {
			golden(t, program, exitOK)
		})
	}
}

// As mensagens de erro, com o trecho e o ^, ficam guardadas em
// testdata/erros: qualquer mudança no formato aparece no teste.
func TestErrorMessages(t *testing.T) {
	for _, program := range programs(t, "testdata/erros") {
		t.Run(path.Base(program), func(t *testing.T) {
			golden(t, program, exitError)
		})
	}
}

func TestCommandLine(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		stdin      string
		wantCode   int
		wantOut    string // a saída padrão inteira
		wantErrHas string // um trecho da saída de erros
	}{
		{"-e mostra o valor", []string{"-e", "var x = 7; x // 2"}, "", exitOK, "3\n", ""},
		{"-e mostra textos com aspas", []string{"-e", `"a" + "b"`}, "", exitOK, "\"ab\"\n", ""},
		{"-e não mostra nulo", []string{"-e", `escreva("oi")`}, "", exitOK, "oi\n", ""},
		{"-e vazio", []string{"-e", ""}, "", exitOK, "", ""},
		{"-e com leia", []string{"-e", `"olá, " + leia()`}, "Ana\n", exitOK, "\"olá, Ana\"\n", ""},
		{"-e com erro de execução", []string{"-e", "1 // 0"}, "", exitError, "",
			"Erro de execução na linha 1, coluna 3:\n  1 | 1 // 0\n    |   ^\nDivisão por zero.\n"},
		{"-e com erro de sintaxe", []string{"-e", "1 +"}, "", exitError, "", "Erro de sintaxe na linha 1, coluna 4"},
		{"-ast", []string{"-ast", "1 + 2 * 3"}, "", exitOK, "(1 + (2 * 3))\n", ""},
		{"-ast com erro", []string{"-ast", "(1"}, "", exitError, "", "Erro de sintaxe na linha 1, coluna 3"},
		{"-versao", []string{"-versao"}, "", exitOK, "Caju " + version + "\n", ""},
		{"-h", []string{"-h"}, "", exitOK, usage, ""},
		{"opção desconhecida", []string{"-x"}, "", exitUsage, "", "Erro: opção desconhecida: -x.\n\nUso:"},
		{"opção sem valor", []string{"-e"}, "", exitUsage, "", "Erro: a opção -e precisa de um valor."},
		{"duas opções", []string{"-e", "1", "-ast", "1"}, "", exitUsage, "", "use uma opção de cada vez"},
		{"dois arquivos", []string{"a.caju", "b.caju"}, "", exitUsage, "", "no máximo um arquivo"},
		{"arquivo e -e", []string{"-e", "1", "a.caju"}, "", exitUsage, "", "use uma opção de cada vez"},
		{"arquivo que não existe", []string{"nao_existe.caju"}, "", exitUsage, "",
			"Erro: o arquivo 'nao_existe.caju' não existe.\n"},
		{"pasta", []string{"testdata"}, "", exitUsage, "", "Erro: 'testdata' é uma pasta, e não um arquivo.\n"},
		{"REPL", nil, "1 + 1\n", exitOK, "Caju " + version + ". Digite :ajuda para ver os comandos, " +
			"ou :sair para sair.\ncaju> 2\ncaju> \n", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := run(tt.args, strings.NewReader(tt.stdin), &stdout, &stderr)
			if code != tt.wantCode {
				t.Errorf("código de saída %d, esperava %d (erros: %q)", code, tt.wantCode, stderr.String())
			}
			if stdout.String() != tt.wantOut {
				t.Errorf("saída %q, esperava %q", stdout.String(), tt.wantOut)
			}
			if tt.wantErrHas == "" && stderr.Len() > 0 {
				t.Errorf("erros inesperados: %q", stderr.String())
			}
			if !strings.Contains(stderr.String(), tt.wantErrHas) {
				t.Errorf("os erros\n%s\nnão contêm\n%s", stderr.String(), tt.wantErrHas)
			}
		})
	}
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, os.ErrClosed }

// Se a saída não aceitar a escrita, como um pipe fechado, o erro aparece na
// saída de erros, e não some.
func TestOutputFailure(t *testing.T) {
	var stderr bytes.Buffer
	code := run([]string{"-e", `escreva("oi")`}, strings.NewReader(""), failingWriter{}, &stderr)
	if code != exitError || !strings.Contains(stderr.String(), "não foi possível escrever a saída") {
		t.Errorf("código %d, erros %q", code, stderr.String())
	}
}
