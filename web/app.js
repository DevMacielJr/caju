// Página do playground: o editor, os exemplos e o controle das execuções.
// O interpretador roda num Web Worker (worker.js), fora da thread da
// página, para que um laço infinito não trave a aba.
"use strict";

const $ = (id) => document.getElementById(id);
const editor = $("codigo");
const entrada = $("entrada");
const saida = $("saida");
const statusEl = $("status");
const seletor = $("exemplos");
const botaoExecutar = $("executar");
const botaoParar = $("parar");
const botaoCompartilhar = $("compartilhar");

// A saída mostrada tem limite: um programa que escreve sem parar encheria a
// memória da aba. Passando dele, a execução é interrompida.
const LIMITE_SAIDA = 1_000_000;
const CHAVE_RASCUNHO = "caju-rascunho";

// O módulo WebAssembly é compilado uma vez e reaproveitado por todos os
// workers: compilar os poucos megabytes do interpretador leva mais tempo
// que criar um worker.
const modulo = carregarModulo();

let worker = null;
let terminou = false;
let tamanhoSaida = 0;
let inicio = 0;
let relogio = 0;
let exemplos = [];
let exemploCarregado = "";

async function carregarModulo() {
  const resposta = await fetch("caju.wasm");
  if (!resposta.ok) {
    throw new Error(`não foi possível baixar caju.wasm (${resposta.status})`);
  }
  // compileStreaming compila enquanto baixa, mas exige o tipo
  // application/wasm; alguns servidores locais não o mandam
  if (WebAssembly.compileStreaming && resposta.headers.get("Content-Type") === "application/wasm") {
    return WebAssembly.compileStreaming(resposta);
  }
  return WebAssembly.compile(await resposta.arrayBuffer());
}

function executar() {
  if (worker) {
    encerrarWorker();
  }
  saida.textContent = "";
  tamanhoSaida = 0;
  terminou = false;
  botaoExecutar.disabled = true;
  botaoParar.disabled = false;
  inicio = performance.now();
  mostrarStatus("Executando…");
  relogio = setInterval(() => {
    mostrarStatus(`Executando… ${formatarTempo(performance.now() - inicio)}`);
  }, 500);

  modulo.then((mod) => {
    worker = new Worker("worker.js");
    worker.onmessage = (evento) => tratarMensagem(evento.data);
    worker.onerror = (evento) => {
      escrever(`O worker falhou: ${evento.message}\n`, "erro");
      finalizar("A execução falhou.");
    };
    worker.postMessage({ modulo: mod, codigo: editor.value, entrada: entrada.value });
  }).catch((err) => {
    escrever(`Não foi possível carregar o interpretador: ${err.message}\n`, "erro");
    finalizar("A execução falhou.");
  });
}

function tratarMensagem(msg) {
  switch (msg.tipo) {
    case "saida":
      escrever(msg.texto);
      break;
    case "erro":
      escrever(msg.texto, "erro");
      break;
    case "valor":
      escrever(msg.texto + "\n", "valor");
      break;
    case "fim":
      terminou = true;
      finalizar(msg.ok
        ? `Concluído em ${formatarTempo(msg.ms)}.`
        : `Terminou com erro, em ${formatarTempo(msg.ms)}.`);
      break;
    case "encerrou":
      // Normalmente chega depois de "fim". Sozinho, quer dizer que o Go caiu,
      // como num estouro de memória
      if (!terminou) {
        const detalhe = msg.erros ? `\n\n${msg.erros}` : "";
        escrever(`O interpretador parou inesperadamente (código ${msg.codigo}).${detalhe}\n`, "erro");
        finalizar("O interpretador parou inesperadamente.");
      }
      encerrarWorker();
      break;
    default:
      break;
  }
}

function escrever(texto, classe) {
  if (tamanhoSaida >= LIMITE_SAIDA) {
    return;
  }
  const cabe = LIMITE_SAIDA - tamanhoSaida;
  const cortado = texto.length > cabe;
  if (cortado) {
    texto = texto.slice(0, cabe);
  }
  tamanhoSaida += texto.length;

  // Só rola até o fim se a pessoa já estava no fim, para não atrapalhar
  // quem subiu para ler o começo da saída
  const noFim = saida.scrollHeight - saida.scrollTop - saida.clientHeight < 40;
  if (classe) {
    const span = document.createElement("span");
    span.className = classe;
    span.textContent = texto;
    saida.append(span);
  } else {
    saida.append(texto);
  }
  if (noFim) {
    saida.scrollTop = saida.scrollHeight;
  }

  if (cortado) {
    const aviso = document.createElement("span");
    aviso.className = "aviso";
    aviso.textContent = "\n[A saída passou de 1 milhão de caracteres; a execução foi interrompida.]\n";
    saida.append(aviso);
    encerrarWorker();
    finalizar("Interrompido: saída longa demais.");
  }
}

function parar() {
  if (!worker) {
    return;
  }
  encerrarWorker();
  const aviso = document.createElement("span");
  aviso.className = "aviso";
  aviso.textContent = "\n[Execução interrompida.]\n";
  saida.append(aviso);
  finalizar(`Parado depois de ${formatarTempo(performance.now() - inicio)}.`);
}

function encerrarWorker() {
  if (worker) {
    worker.terminate();
    worker = null;
  }
}

function finalizar(texto) {
  clearInterval(relogio);
  botaoExecutar.disabled = false;
  botaoParar.disabled = true;
  mostrarStatus(texto);
}

function mostrarStatus(texto) {
  statusEl.textContent = texto;
}

function formatarTempo(ms) {
  if (ms < 1000) {
    return `${Math.max(ms, 0).toFixed(ms < 10 ? 1 : 0)} ms`;
  }
  return `${(ms / 1000).toFixed(1).replace(".", ",")} s`;
}

// --- Exemplos ---

async function carregarExemplos() {
  try {
    const resposta = await fetch("examples.json");
    exemplos = await resposta.json();
  } catch {
    exemplos = [];
  }
  seletor.textContent = "";
  const vazio = new Option("Escolha um exemplo…", "");
  seletor.append(vazio);
  for (const ex of exemplos) {
    seletor.append(new Option(ex.titulo, ex.nome));
  }
  seletor.disabled = exemplos.length === 0;
}

function abrirExemplo(nome) {
  const ex = exemplos.find((e) => e.nome === nome);
  if (!ex) {
    return;
  }
  const editado = editor.value.trim() !== "" && editor.value !== exemploCarregado;
  if (editado && !confirm("Trocar o código atual pelo exemplo? O que você escreveu será perdido.")) {
    seletor.value = "";
    return;
  }
  editor.value = ex.codigo;
  entrada.value = ex.entrada || "";
  entrada.closest("details").open = Boolean(ex.entrada);
  exemploCarregado = ex.codigo;
  salvarRascunho();
  history.replaceState(null, "", location.pathname);
  editor.focus();
}

// --- Compartilhar: o código vai no endereço, depois do # ---
// O que vem depois do # não é enviado ao servidor: o link carrega o código
// sem que ele saia do navegador de quem abre.

function codificar(texto) {
  const bytes = new TextEncoder().encode(texto);
  let binario = "";
  for (const b of bytes) {
    binario += String.fromCharCode(b);
  }
  return btoa(binario).replaceAll("+", "-").replaceAll("/", "_").replace(/=+$/, "");
}

function decodificar(texto) {
  const binario = atob(texto.replaceAll("-", "+").replaceAll("_", "/"));
  const bytes = Uint8Array.from(binario, (c) => c.charCodeAt(0));
  return new TextDecoder().decode(bytes);
}

async function compartilhar() {
  const link = `${location.origin}${location.pathname}#codigo=${codificar(editor.value)}`;
  history.replaceState(null, "", link);
  try {
    await navigator.clipboard.writeText(link);
    mostrarStatus("Link copiado: quem abrir verá este código.");
  } catch {
    mostrarStatus("O link está na barra de endereço; copie de lá.");
  }
}

function codigoDoEndereco() {
  const params = new URLSearchParams(location.hash.slice(1));
  const codigo = params.get("codigo");
  if (codigo === null) {
    return null;
  }
  try {
    return decodificar(codigo);
  } catch {
    return null;
  }
}

// --- Rascunho: o código fica guardado neste navegador entre visitas ---

function salvarRascunho() {
  try {
    localStorage.setItem(CHAVE_RASCUNHO, JSON.stringify({ codigo: editor.value, entrada: entrada.value }));
  } catch {
    // Sem localStorage (modo privado em alguns navegadores): segue sem rascunho
  }
}

function lerRascunho() {
  try {
    return JSON.parse(localStorage.getItem(CHAVE_RASCUNHO));
  } catch {
    return null;
  }
}

// --- Editor ---

// Tab insere quatro espaços. Para não prender quem usa só o teclado, Esc
// libera o próximo Tab para sair do editor.
let liberarTab = false;
editor.addEventListener("keydown", (evento) => {
  if (evento.key === "Enter" && (evento.ctrlKey || evento.metaKey)) {
    evento.preventDefault();
    if (!botaoExecutar.disabled) {
      executar();
    }
    return;
  }
  if (evento.key === "Escape") {
    liberarTab = true;
    return;
  }
  if (evento.key === "Tab" && !evento.shiftKey && !liberarTab) {
    evento.preventDefault();
    editor.setRangeText("    ", editor.selectionStart, editor.selectionEnd, "end");
    salvarRascunho();
    return;
  }
  liberarTab = false;
});
editor.addEventListener("input", salvarRascunho);
entrada.addEventListener("input", salvarRascunho);

botaoExecutar.addEventListener("click", executar);
botaoParar.addEventListener("click", parar);
botaoCompartilhar.addEventListener("click", compartilhar);
seletor.addEventListener("change", () => abrirExemplo(seletor.value));

// --- Início: o código do link, ou o rascunho, ou o primeiro exemplo ---

async function iniciar() {
  const exemplosProntos = carregarExemplos();

  const doLink = codigoDoEndereco();
  const rascunho = lerRascunho();
  if (doLink !== null) {
    editor.value = doLink;
  } else if (rascunho && rascunho.codigo) {
    editor.value = rascunho.codigo;
    entrada.value = rascunho.entrada || "";
  } else {
    await exemplosProntos;
    if (exemplos.length > 0) {
      editor.value = exemplos[0].codigo;
      exemploCarregado = exemplos[0].codigo;
    }
  }

  try {
    await modulo;
    botaoExecutar.disabled = false;
    mostrarStatus("Pronto. Aperte Executar ou Ctrl + Enter.");
  } catch (err) {
    mostrarStatus(`Não foi possível carregar o interpretador: ${err.message}`);
  }
}

iniciar();
