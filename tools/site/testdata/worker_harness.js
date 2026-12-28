// Roda o web/worker.js de verdade dentro do Node, imitando o pouco que um
// Web Worker tem e o Node não: self, importScripts e postMessage. Usado por
// worker_test.go.
//
// Uso: node worker_harness.js <pasta do site>  (lê {codigo, entrada} da
// entrada padrão e escreve as mensagens do worker em JSON na saída)
"use strict";

const fs = require("fs");
const path = require("path");

const site = process.argv[2];
const pedido = JSON.parse(fs.readFileSync(0, "utf8"));
const mensagens = [];

globalThis.self = globalThis;
globalThis.importScripts = (...arquivos) => {
  for (const arquivo of arquivos) {
    // eval indireto: o script roda no escopo global, como num worker
    (0, eval)(fs.readFileSync(path.join(site, arquivo), "utf8"));
  }
};
globalThis.postMessage = (msg) => {
  mensagens.push(msg);
  if (msg.tipo === "encerrou") {
    process.stdout.write(JSON.stringify(mensagens));
  }
};

importScripts("worker.js");

WebAssembly.compile(fs.readFileSync(path.join(site, "caju.wasm"))).then((modulo) => {
  self.onmessage({ data: { modulo, codigo: pedido.codigo, entrada: pedido.entrada } });
});
