// Comando site gera o playground (a pasta web/ mais o interpretador em
// WebAssembly e os exemplos) numa pasta pronta para o GitHub Pages:
//
//	go run ./tools/site                 # gera em _site
//	go run ./tools/site -serve          # gera e serve em http://localhost:8080
//	go run ./tools/site -out pasta      # gera em outra pasta
//
// O que ele faz:
//
//  1. compila cmd/caju-wasm com GOOS=js GOARCH=wasm;
//  2. confere se web/wasm_exec.js é igual, byte a byte, ao do Go que
//     compilou: o arquivo muda entre versões, e um wasm_exec.js de outra
//     versão quebra o playground sem mensagem clara;
//  3. copia os arquivos de web/, menos a documentação;
//  4. junta os exemplos de examples/ em examples.json.
package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

// marker fica na pasta gerada. Só uma pasta com ele é apagada antes de
// gerar de novo: -out . não apaga o projeto por engano.
const marker = ".gerado-pelo-tools-site"

// order é a ordem dos exemplos no menu, do mais simples ao mais longo. Os
// que não estão aqui vêm depois, em ordem alfabética.
var order = []string{"ola", "fatorial", "fibonacci", "ordenacao", "closures", "palavras", "primos", "tabuada"}

type example struct {
	Nome    string `json:"nome"`
	Titulo  string `json:"titulo"`
	Codigo  string `json:"codigo"`
	Entrada string `json:"entrada,omitempty"`
}

func main() {
	log.SetFlags(0)
	out := flag.String("out", "_site", "pasta onde o site é gerado")
	serve := flag.Bool("serve", false, "serve o site gerado em -addr")
	addr := flag.String("addr", "localhost:8080", "endereço do servidor local")
	flag.Parse()

	if err := build(*out); err != nil {
		log.Fatalf("Erro: %v", err)
	}
	log.Printf("Site gerado em %s", *out)

	if *serve {
		log.Printf("Servindo em http://%s (Ctrl+C para parar)", *addr)
		handler := noCache(http.FileServer(http.Dir(*out)))
		log.Fatal(http.ListenAndServe(*addr, handler))
	}
}

func build(out string) error {
	if err := cleanOutput(out); err != nil {
		return err
	}
	if err := os.MkdirAll(out, 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(out, marker), nil, 0o644); err != nil {
		return err
	}
	if err := checkWasmExec(); err != nil {
		return err
	}
	if err := buildWasm(filepath.Join(out, "caju.wasm")); err != nil {
		return err
	}
	if err := copyWeb(out); err != nil {
		return err
	}
	return writeExamples(filepath.Join(out, "examples.json"))
}

// cleanOutput apaga a pasta de uma geração anterior, mas só se ela tiver o
// marcador.
func cleanOutput(out string) error {
	if _, err := os.Stat(out); errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if _, err := os.Stat(filepath.Join(out, marker)); err != nil {
		return fmt.Errorf("a pasta %s já existe e não foi gerada por este comando; escolha outra com -out", out)
	}
	return os.RemoveAll(out)
}

func goEnv(name string) (string, error) {
	cmd := exec.Command("go", "env", name)
	cmd.Stderr = os.Stderr
	value, err := cmd.Output()
	return strings.TrimSpace(string(value)), err
}

func checkWasmExec() error {
	goroot, err := goEnv("GOROOT")
	if err != nil {
		return fmt.Errorf("go env GOROOT: %w", err)
	}
	version, _ := goEnv("GOVERSION")
	official := filepath.Join(goroot, "lib", "wasm", "wasm_exec.js")
	want, err := os.ReadFile(official)
	if err != nil {
		return fmt.Errorf("não foi possível ler o wasm_exec.js do Go: %w", err)
	}
	got, err := os.ReadFile(filepath.Join("web", "wasm_exec.js"))
	if err != nil {
		return fmt.Errorf("rode o comando na raiz do projeto: %w", err)
	}
	if !bytes.Equal(got, want) {
		return fmt.Errorf("web/wasm_exec.js não é o do %s. Copie o arquivo novo:\n\tcp %q web/wasm_exec.js",
			version, official)
	}
	return nil
}

func buildWasm(dest string) error {
	// -trimpath tira os caminhos desta máquina do binário; -s -w tiram a
	// tabela de símbolos e as informações de depuração, que só aumentariam
	// o download
	cmd := exec.Command("go", "build", "-trimpath", "-ldflags=-s -w", "-o", dest, "./cmd/caju-wasm")
	cmd.Env = append(os.Environ(), "GOOS=js", "GOARCH=wasm")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("compilar o WebAssembly: %w", err)
	}
	return nil
}

func copyWeb(out string) error {
	entries, err := os.ReadDir("web")
	if err != nil {
		return err
	}
	for _, e := range entries {
		if e.IsDir() || strings.HasSuffix(e.Name(), ".md") {
			continue
		}
		data, err := os.ReadFile(filepath.Join("web", e.Name()))
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(out, e.Name()), data, 0o644); err != nil {
			return err
		}
	}
	return nil
}

func writeExamples(dest string) error {
	files, err := filepath.Glob(filepath.Join("examples", "*.caju"))
	if err != nil {
		return err
	}
	var list []example
	for _, file := range files {
		code, err := os.ReadFile(file)
		if err != nil {
			return err
		}
		name := strings.TrimSuffix(filepath.Base(file), ".caju")
		input, err := os.ReadFile(strings.TrimSuffix(file, ".caju") + ".entrada")
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		list = append(list, example{
			Nome:    name,
			Titulo:  title(name, string(code)),
			Codigo:  string(code),
			Entrada: string(input),
		})
	}
	slices.SortStableFunc(list, func(a, b example) int {
		ia, ib := rank(a.Nome), rank(b.Nome)
		if ia != ib {
			return ia - ib
		}
		return strings.Compare(a.Nome, b.Nome)
	})
	data, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(dest, data, 0o644)
}

func rank(name string) int {
	if i := slices.Index(order, name); i >= 0 {
		return i
	}
	return len(order)
}

// title é a primeira linha de comentário do exemplo, até o primeiro ponto
// ou dois-pontos: "# Fatorial de duas formas: ..." vira "Fatorial de duas
// formas". Sem comentário, fica o nome do arquivo.
func title(name, code string) string {
	sc := bufio.NewScanner(strings.NewReader(code))
	if sc.Scan() {
		if line, ok := strings.CutPrefix(strings.TrimSpace(sc.Text()), "#"); ok {
			line = strings.TrimSpace(line)
			if i := strings.IndexAny(line, ".:"); i > 0 {
				line = line[:i]
			}
			if line != "" {
				return line
			}
		}
	}
	return name
}

// noCache evita que o navegador guarde versões antigas enquanto se edita a
// página localmente.
func noCache(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		h.ServeHTTP(w, r)
	})
}
