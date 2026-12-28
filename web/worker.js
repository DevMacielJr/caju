// Web Worker que executa um programa Caju. Cada execução usa um worker
// novo, criado pela página (app.js). Assim, o botão "Parar" só precisa
// encerrar o worker com terminate(), o que interrompe até um laço infinito,
// e uma execução nunca herda o estado da anterior.
"use strict";

importScripts("wasm_exec.js");

// O Go escreve na saída de erros (descritor 2) quando o interpretador entra
// em pânico ou fica sem memória. O wasm_exec.js mandaria esse texto para o
// console; aqui ele é guardado para a página mostrar.
const decodificador = new TextDecoder();
let erros = "";
globalThis.fs.writeSync = (fd, buf) => {
  const texto = decodificador.decode(buf, { stream: true });
  if (fd === 2) {
    erros += texto;
  } else {
    self.postMessage({ tipo: "saida", texto });
  }
  return buf.length;
};

// A página manda o módulo já compilado, o código e a entrada para leia().
// O programa Go (cmd/caju-wasm) lê cajuEntrada e responde com postMessage:
// "saida", "erro", "valor" e, no fim, "fim". Depois que o Go termina, o
// worker manda "encerrou"; se "fim" não veio antes, algo deu muito errado.
self.onmessage = async ({ data }) => {
  self.cajuEntrada = { codigo: data.codigo, entrada: data.entrada };
  const go = new Go();
  let codigo = 0;
  go.exit = (c) => { codigo = c; };
  try {
    const instancia = await WebAssembly.instantiate(data.modulo, go.importObject);
    await go.run(instancia);
    self.postMessage({ tipo: "encerrou", codigo, erros });
  } catch (err) {
    self.postMessage({ tipo: "encerrou", codigo: -1, erros: erros + String(err) });
  }
};
