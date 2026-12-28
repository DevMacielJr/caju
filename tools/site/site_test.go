package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

type workerMessage struct {
	Tipo   string  `json:"tipo"`
	Texto  string  `json:"texto"`
	OK     bool    `json:"ok"`
	Codigo int     `json:"codigo"`
	Erros  string  `json:"erros"`
	MS     float64 `json:"ms"`
}

// buildSite gera o site numa pasta temporária. O gerador usa caminhos
// relativos à raiz do projeto, como quando é rodado com go run.
func buildSite(t *testing.T) string {
	t.Helper()
	t.Chdir(filepath.Join("..", ".."))
	out := filepath.Join(t.TempDir(), "site")
	if err := build(out); err != nil {
		t.Fatal(err)
	}
	return out
}

// TestWorker roda o worker.js do site gerado dentro do Node, com o
// interpretador em WebAssembly: é o caminho do playground inteiro, menos a
// página. Sem Node, o teste é pulado.
func TestWorker(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node não encontrado")
	}
	site := buildSite(t)
	harness, err := filepath.Abs(filepath.Join("tools", "site", "testdata", "worker_harness.js"))
	if err != nil {
		t.Fatal(err)
	}

	run := func(code, input string) []workerMessage {
		t.Helper()
		request, _ := json.Marshal(map[string]string{"codigo": code, "entrada": input})
		cmd := exec.Command(node, harness, site)
		cmd.Stdin = bytes.NewReader(request)
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("node: %v\n%s", err, stderr.String())
		}
		var msgs []workerMessage
		if err := json.Unmarshal(out, &msgs); err != nil {
			t.Fatalf("saída do worker: %v\n%s", err, out)
		}
		return msgs
	}

	t.Run("programa com leia", func(t *testing.T) {
		msgs := run("escreva(\"olá, \" + leia())\ntamanho(\"ação\")", "Caju\n")
		kinds := make([]string, len(msgs))
		for i, m := range msgs {
			kinds[i] = m.Tipo
		}
		if got := strings.Join(kinds, " "); got != "saida valor fim encerrou" {
			t.Fatalf("mensagens: %s (%+v)", got, msgs)
		}
		if msgs[0].Texto != "olá, Caju\n" || msgs[1].Texto != "4" || !msgs[2].OK || msgs[3].Codigo != 0 {
			t.Errorf("mensagens: %+v", msgs)
		}
	})

	t.Run("erro de execução", func(t *testing.T) {
		msgs := run("função f() { retorne 1 // 0 }\nf()", "")
		if len(msgs) != 3 || msgs[0].Tipo != "erro" || msgs[1].OK {
			t.Fatalf("mensagens: %+v", msgs)
		}
		if !strings.Contains(msgs[0].Texto, "Divisão por zero.") || !strings.Contains(msgs[0].Texto, "f, chamada na linha 2") {
			t.Errorf("erro: %s", msgs[0].Texto)
		}
	})

	t.Run("os exemplos rodam", func(t *testing.T) {
		data, err := os.ReadFile(filepath.Join(site, "examples.json"))
		if err != nil {
			t.Fatal(err)
		}
		var examples []example
		if err := json.Unmarshal(data, &examples); err != nil {
			t.Fatal(err)
		}
		for _, ex := range examples {
			msgs := run(ex.Codigo, ex.Entrada)
			if end := msgs[len(msgs)-2]; end.Tipo != "fim" || !end.OK {
				t.Errorf("%s: %+v", ex.Nome, msgs)
			}
		}
	})
}

func TestSiteContents(t *testing.T) {
	site := buildSite(t)
	for _, name := range []string{"index.html", "app.js", "worker.js", "style.css", "wasm_exec.js", "caju.wasm", "examples.json"} {
		if _, err := os.Stat(filepath.Join(site, name)); err != nil {
			t.Errorf("falta %s: %v", name, err)
		}
	}
	if _, err := os.Stat(filepath.Join(site, "README.md")); err == nil {
		t.Error("a documentação de web/ não deveria ir para o site")
	}

	var examples []example
	data, _ := os.ReadFile(filepath.Join(site, "examples.json"))
	if err := json.Unmarshal(data, &examples); err != nil {
		t.Fatal(err)
	}
	if len(examples) < len(order) || examples[0].Nome != "ola" || examples[len(order)-1].Nome != "tabuada" {
		t.Errorf("ordem dos exemplos: %+v", examples)
	}
	for _, ex := range examples {
		if ex.Nome == "tabuada" && ex.Entrada == "" {
			t.Error("o exemplo tabuada deveria trazer a entrada para leia()")
		}
	}

	// Gerar de novo na mesma pasta funciona: ela tem o marcador
	if err := build(site); err != nil {
		t.Errorf("gerar de novo: %v", err)
	}
}

func TestCleanOutputRefusesOtherFolders(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "importante.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := cleanOutput(dir); err == nil || !strings.Contains(err.Error(), "não foi gerada por este comando") {
		t.Errorf("erro: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "importante.txt")); err != nil {
		t.Error("o arquivo foi apagado")
	}
	if err := cleanOutput(filepath.Join(dir, "nao-existe")); err != nil {
		t.Errorf("pasta que não existe: %v", err)
	}
}

func TestTitle(t *testing.T) {
	tests := []struct{ code, want string }{
		{"# Fatorial de duas formas: com recursão.\n", "Fatorial de duas formas"},
		{"# Conta palavras.\n", "Conta palavras"},
		{"#   Sem ponto\n", "Sem ponto"},
		{"var x = 1\n", "arquivo"},
		{"#\n", "arquivo"},
		{"", "arquivo"},
	}
	for _, tt := range tests {
		if got := title("arquivo", tt.code); got != tt.want {
			t.Errorf("title(%q) = %q, esperava %q", tt.code, got, tt.want)
		}
	}
}

// Um wasm_exec.js diferente do Go que compila faz o gerador parar, com o
// comando para copiar o certo.
func TestWasmExecMismatch(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "web"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "web", "wasm_exec.js"), []byte("// outra versão\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)
	err := checkWasmExec()
	if err == nil || !strings.Contains(err.Error(), "web/wasm_exec.js não é o do go") ||
		!strings.Contains(err.Error(), "cp ") {
		t.Errorf("erro: %v", err)
	}

	// Sem o arquivo, o erro diz para rodar na raiz do projeto
	t.Chdir(t.TempDir())
	if err := checkWasmExec(); err == nil || !strings.Contains(err.Error(), "raiz do projeto") {
		t.Errorf("sem web/: %v", err)
	}
}

func TestNoCache(t *testing.T) {
	h := noCache(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("ok"))
	}))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Header().Get("Cache-Control") != "no-store" || rec.Body.String() != "ok" {
		t.Errorf("cabeçalhos %v, corpo %q", rec.Header(), rec.Body.String())
	}
}
