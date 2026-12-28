# Caju

[![CI](https://github.com/DevMacielJr/caju/actions/workflows/ci.yml/badge.svg)](https://github.com/DevMacielJr/caju/actions/workflows/ci.yml)
[![Playground](https://github.com/DevMacielJr/caju/actions/workflows/pages.yml/badge.svg)](https://devmacieljr.github.io/caju/)

Caju é uma linguagem de programação pequena, com palavras-chave em português, e um interpretador escrito em Go do zero: o lexer e o parser são escritos à mão, sem geradores de parser, e o projeto não tem nenhuma dependência além da biblioteca padrão. O nome homenageia o caju, símbolo do Rio Grande do Norte.

**[Experimente no navegador →](https://devmacieljr.github.io/caju/)** O playground roda o interpretador compilado para WebAssembly, sem servidor.

```
função conte(palavras) {
    var contagem = {}
    para p em palavras {
        se contém(contagem, p) {
            contagem[p] = contagem[p] + 1
        } senão {
            contagem[p] = 1
        }
    }
    retorne contagem
}

var frutas = ["caju", "manga", "caju", "acerola", "caju"]
escreva(conte(frutas))    # {"caju": 3, "manga": 1, "acerola": 1}
```

## Destaques

- **Interpretador completo, escrito à mão:** lexer rune por rune, Pratt parser para as expressões, descida recursiva para os comandos e um avaliador que percorre a árvore (*tree-walking*).
- **Uma linguagem de verdade, ainda que pequena:** inteiros, decimais, textos, lógicos, nulo, listas e dicionários; `se`, `enquanto` e `para`; funções com recursão e closures; 12 funções nativas.
- **Erros feitos para quem está aprendendo:** em português, com a linha, um `^` embaixo da coluna, uma dica de como corrigir e o rastro das chamadas.
- **Modo interativo** que percebe sozinho quando um comando continua na linha seguinte.
- **Playground no navegador**, com o interpretador em WebAssembly num Web Worker e um botão **Parar** que interrompe até um laço infinito.
- **Testado em profundidade:** testes de tabela, testes golden, fuzzing de cada etapa do interpretador e mais de 96% de cobertura, tudo na integração contínua.

## Sumário

- [Como instalar e rodar](#como-instalar-e-rodar)
- [Guia da linguagem](#guia-da-linguagem)
- [Como o interpretador funciona](#como-o-interpretador-funciona)
- [Decisões técnicas](#decisões-técnicas)
- [Testes](#testes) e [integração contínua](#integração-contínua)
- [Limitações e próximos passos](#limitações-e-próximos-passos)
- [Como o projeto foi construído](#como-o-projeto-foi-construído)
- [Licença](#licença)

## Como instalar e rodar

**Pré-requisito:** Go 1.21 ou mais recente. O `go.mod` pede o Go 1.27.5 (diretiva `toolchain`). Se a sua versão for mais antiga, o próprio comando `go` baixa a 1.27.5 na primeira execução, desde que `GOTOOLCHAIN` esteja com o valor padrão, `auto`.

```bash
git clone https://github.com/DevMacielJr/caju.git
cd caju
go run ./cmd/caju                          # abre o modo interativo (REPL)
go run ./cmd/caju examples/fatorial.caju   # executa um arquivo
go run ./cmd/caju -e "var x = 7; x // 2"   # executa e mostra o valor da última expressão
go run ./cmd/caju -ast "1 + 2 * 3 == 7 e não falso"   # mostra a árvore sintática
go run ./cmd/caju -versao
```

Para instalar o comando `caju`: `go install ./cmd/caju`. O executável vai para a pasta `bin` do `go env GOPATH`.

O comando termina com código 0 quando tudo dá certo, 1 quando o programa Caju tem um erro e 2 quando o comando é usado errado ou o arquivo não abre.

### Modo interativo

```
caju> var nomes = ["Ana", "Bia"]
caju> para n em nomes {
  ...     escreva("Olá,", n)
  ... }
Olá, Ana
Olá, Bia
caju> tamanho(nomes) * 10
20
```

Enquanto falta um `}` ou o resto de uma expressão, o REPL mostra `...` e espera a próxima linha. Os comandos são `:ajuda`, `:limpar` (apaga as variáveis) e `:sair`. Ctrl+D, ou Ctrl+Z e Enter no Windows, também encerra.

### Playground

O [playground](https://devmacieljr.github.io/caju/) tem os exemplos, uma caixa de entrada para `leia()`, o botão **Parar** e um link para compartilhar o código. O código não sai do navegador de quem o escreve. Para rodá-lo localmente:

```bash
go run ./tools/site -serve    # gera em _site e serve em http://localhost:8080
```

Os detalhes estão em [`web/README.md`](web/README.md).

### Exemplos

A pasta [`examples`](examples) tem programas completos: [`ola`](examples/ola.caju), [`fatorial`](examples/fatorial.caju), [`fibonacci`](examples/fibonacci.caju) (recursão, memorização com closure e laço), [`ordenacao`](examples/ordenacao.caju) (bolha, inserção e quicksort), [`closures`](examples/closures.caju), [`palavras`](examples/palavras.caju) (contagem com dicionário), [`primos`](examples/primos.caju) (crivo de Eratóstenes) e [`tabuada`](examples/tabuada.caju), que usa `leia()`. Ao lado de cada um, o arquivo `.saida` guarda a saída esperada, conferida nos testes.

## Guia da linguagem

### Valores e variáveis

```
# Comentários começam com # e vão até o fim da linha
var idade = 20            # inteiro (64 bits)
var altura = 1.75         # decimal
var nome = "Ana\tSilva"   # texto; escapes: \n \t \r \" \\
var ativo = verdadeiro    # lógico: verdadeiro ou falso
var nada = nulo
var notas = [7, 8.5, 10]  # lista
var aluno = {"nome": "Ana", "notas": notas}   # dicionário

idade = idade + 1         # atribuição: só para variáveis já declaradas
notas[0] = 9              # e para elementos de listas e dicionários
```

Toda variável é declarada com `var` e um valor inicial. Os comandos terminam no fim da linha; o `;` só é necessário para escrever dois comandos na mesma linha. Uma variável vale no bloco `{ }` em que foi declarada.

### Operadores

Do que se calcula por último para o que se calcula primeiro:

| Operadores | O que fazem |
| --- | --- |
| `ou` | Ou lógico, com curto-circuito |
| `e` | E lógico, com curto-circuito |
| `não` | Negação lógica |
| `==` `!=` | Igualdade; listas e dicionários se comparam pelo conteúdo |
| `<` `<=` `>` `>=` | Comparação de números ou de textos |
| `+` `-` | Soma e subtração; `+` também junta textos |
| `*` `/` `//` `%` | `/` sempre dá decimal; `//` é a divisão inteira, arredondada para baixo; `%` é o resto |
| `-` | Número negativo |
| `f(x)` `l[i]` | Chamada de função e acesso por índice |

`7 / 2` é `3.5`, `7 // 2` é `3` e `-7 // 2` é `-4`, como em Python. Comparações não se encadeiam: escreva `a < b e b < c`, e não `a < b < c`.

### Controle de fluxo

```
se nota >= 7 {
    escreva("aprovado")
} senão se nota >= 5 {
    escreva("recuperação")
} senão {
    escreva("reprovado")
}

var i = 0
enquanto i < 3 {
    i = i + 1
}

para n em [1, 2, 3, 4] {      # percorre listas, textos e as chaves de dicionários
    se n == 2 { continue }
    se n == 4 { pare }
    escreva(n)
}

para i em intervalo(10) { }   # de 0 a 9
```

`se` e `enquanto` só aceitam valores lógicos: `se 0 { }` é um erro, com a dica de usar uma comparação.

### Funções

```
função area(largura, altura) {
    retorne largura * altura
}

var dobro = função(x) { retorne x * 2 }   # função anônima

# Uma função enxerga as variáveis de onde foi criada (closure)
função crie_contador() {
    var total = 0
    retorne função() {
        total = total + 1
        retorne total
    }
}
var proximo = crie_contador()
proximo()
escreva(proximo())    # 2
```

Funções são valores: podem ser guardadas, passadas e devolvidas. Uma função sem `retorne` devolve `nulo`. A recursão vai até 10.000 chamadas aninhadas.

### Funções nativas

| Função | O que faz |
| --- | --- |
| `escreva(valores...)` | Mostra os valores separados por espaço e pula a linha |
| `leia(mensagem)` | Mostra a mensagem e devolve a linha digitada, ou `nulo` no fim da entrada |
| `tamanho(x)` | Caracteres de um texto, elementos de uma lista ou pares de um dicionário |
| `tipo(x)` | O nome do tipo: `"inteiro"`, `"decimal"`, `"texto"`, `"lógico"`, `"nulo"`, `"lista"`, `"dicionário"` ou `"função"` |
| `texto(x)`, `inteiro(x)`, `decimal(x)` | Conversões: `inteiro("42")`, `texto(3.5)`, `decimal("2.5")` |
| `adicione(lista, valor)` | Acrescenta no fim da lista |
| `remova(lista, índice)`, `remova(dicionário, chave)` | Remove e devolve o valor |
| `chaves(dicionário)` | Lista com as chaves, na ordem de inserção |
| `intervalo(fim)`, `intervalo(início, fim, passo)` | Lista de inteiros, sem incluir o fim, como o `range` do Python |
| `contém(coleção, valor)` | Se a lista tem o valor, o dicionário tem a chave ou o texto tem o trecho |

### Palavras reservadas

`var`, `função`, `retorne`, `se`, `senão`, `enquanto`, `para`, `em`, `pare`, `continue`, `verdadeiro`, `falso`, `nulo`, `e`, `ou` e `não`. `funcao`, `senao` e `nao`, sem acento, também valem.

### Mensagens de erro

```
Erro de execução em fatorial.caju, linha 3, coluna 21:
  3 |         retorne n * x
    |                     ^
A variável 'x' não foi declarada.

Chamadas até o erro, da mais recente para a mais antiga:
  fatorial, chamada na linha 5, coluna 17 (repetida 4 vezes)
  fatorial, chamada na linha 8, coluna 9
```

Outros exemplos, todos conferidos nos testes, estão em [`cmd/caju/testdata/erros`](cmd/caju/testdata/erros): cada `.caju` tem ao lado a mensagem que produz, no `.saida`.

## Como o interpretador funciona

```mermaid
flowchart LR
    codigo["código-fonte"] --> lexer["lexer"]
    lexer -- tokens --> parser["parser"]
    parser -- "árvore sintática (AST)" --> avaliador["avaliador"]
    avaliador --> resultado["saída e valor"]
    parser -. "erros de sintaxe" .-> diag["diag"]
    avaliador -. "erros de execução" .-> diag
    diag --> mensagem["mensagem com o trecho e o ^"]
```

1. O **lexer** lê o texto caractere por caractere e o agrupa em tokens: `var`, `x`, `=`, `1`. Ele também insere os `;` no fim das linhas.
2. O **parser** monta a árvore sintática a partir dos tokens. Em `1 + 2 * 3`, a árvore já diz que a multiplicação vem primeiro: `(1 + (2 * 3))`. A opção `-ast` mostra essa árvore.
3. O **avaliador** percorre a árvore e executa cada nó, com um ambiente de variáveis para cada bloco.
4. Os erros de qualquer etapa saem só com a posição e a mensagem; o pacote **diag** os formata para quem lê.

| Pacote | Linhas | O que faz |
| --- | ---: | --- |
| [`internal/token`](internal/token) | 186 | Tipos de token, palavras reservadas e posições |
| [`internal/lexer`](internal/lexer) | 387 | Texto → tokens |
| [`internal/ast`](internal/ast) | 478 | Os nós da árvore sintática |
| [`internal/parser`](internal/parser) | 990 | Tokens → árvore: Pratt parser e descida recursiva |
| [`internal/object`](internal/object) | 564 | Os valores em execução, a igualdade e os ambientes de variáveis |
| [`internal/evaluator`](internal/evaluator) | 1.481 | Executa a árvore; funções nativas e limites |
| [`internal/diag`](internal/diag) | 273 | Formata os erros com o trecho e o rastro |
| [`internal/repl`](internal/repl) | 176 | O modo interativo |
| [`internal/playground`](internal/playground) | 94 | A execução para o navegador |
| [`cmd/caju`](cmd/caju) | 177 | O comando `caju` |
| [`cmd/caju-wasm`](cmd/caju-wasm) | 43 | O interpretador em WebAssembly |
| [`tools/site`](tools/site) | 236 | O gerador do site do playground |
| [`web`](web) | | A página do playground |

São cerca de 5.100 linhas de Go, contando os comentários, e outras 3.900 de testes.

### Por que esta arquitetura

- **Parser à mão, e não gerado (yacc, ANTLR):** um gerador produz o parser a partir de uma gramática e economiza código, mas as mensagens de erro ficam genéricas ("unexpected token") e o projeto ganha uma dependência e uma etapa de geração. À mão, cada erro pode ter uma mensagem e uma dica próprias, e o código mostra como um parser funciona por dentro.
- **Pratt parser, e não uma função por nível de precedência:** na descida recursiva clássica, cada nível (`ou`, `e`, comparação, soma...) vira uma função. No Pratt parser, a precedência fica numa tabela, e um operador novo é uma linha nela. *Precedence climbing* é a mesma ideia com outro nome.
- **Tree-walking, e não uma máquina virtual de bytecode:** linguagens como Python e Lua compilam a árvore para instruções de uma máquina virtual, o que costuma ser várias vezes mais rápido, porque evita percorrer ponteiros e decidir o tipo de cada nó a cada execução. Em troca, exige um compilador, um formato de instruções e uma tabela que ligue cada instrução à posição no código, para as mensagens de erro. Para uma linguagem de ensino, a clareza e as mensagens pesam mais que a velocidade.
- **Erros como valores, e não pânico:** o avaliador devolve `(valor, error)` em cada passo, e o fluxo de `pare`, `continue` e `retorne` é um valor de retorno. `panic` e `recover` deixariam o código mais curto, mas esconderiam os caminhos de saída.

## Decisões técnicas

### Lexer

- **Escrito à mão, rune por rune:** o código é UTF-8, então o lexer lê caracteres (runes) e não bytes. Nomes podem ter acentos, como `ação`, e a coluna das mensagens de erro conta caracteres, como no editor.
- **Fim de linha encerra o comando:** não é preciso escrever `;`. Como no Go, o lexer insere um `;` quando a linha termina em algo que pode encerrar um comando: um nome, um valor, `retorne`, `pare`, `continue`, `)`, `]` ou `}`. Uma linha que termina em `+` continua na seguinte.
- **Quebras de linha livres dentro de `(` e `[`:** como em Python, uma chamada ou uma lista pode ocupar várias linhas. O lexer guarda uma pilha de parênteses, colchetes e chaves abertos. Dentro de `{`, as quebras de linha voltam a encerrar comandos, então uma função escrita dentro de uma chamada funciona.
- **`senão` na mesma linha do `}` ou na seguinte:** pela regra acima, um `}` no fim da linha encerra o comando. Por isso, o Go exige `} else {` na mesma linha. O Caju aceita os dois estilos: o parser ignora o `;` de fim de linha quando o próximo token é `senão`.
- **Erros como tokens:** um erro léxico vira um token `Illegal` com a mensagem e a posição, e a leitura continua. Assim, o parser pode relatar vários erros de uma vez.
- **Mensagens com dica:** `!`, `&&` e aspas simples recebem uma sugestão, como "Para negar, use 'não'".
- **Sinônimos sem acento:** `funcao`, `senao` e `nao` valem como `função`, `senão` e `não`.
- **Números:** `3.14` é decimal, mas `3.` não é aceito. O sinal de `-7` é um operador, e o parser monta o número negativo. `12abc` é um erro, e não o número 12 seguido do nome `abc`.

### Parser

- **Pratt parser nas expressões:** cada token tem uma função para quando começa uma expressão (como `-x`) e outra para quando aparece depois de um valor (como `a + b`). A precedência fica numa tabela, e não em uma função de gramática para cada nível, como na descida recursiva clássica. O núcleo é `parseExpression`, em [`internal/parser/parser.go`](internal/parser/parser.go).
- **Precedência**, da mais fraca para a mais forte: `ou`, `e`, `não`, `==` `!=`, `<` `<=` `>` `>=`, `+` `-`, `*` `/` `//` `%` e o `-` unário. Operadores do mesmo nível associam à esquerda: `1 - 2 - 3` é `(1 - 2) - 3`.
- **`não` abaixo das comparações**, como em Python: `não a == b` é `não (a == b)`.
- **Sem comparações encadeadas:** `a < b < c` seria calculado como `(a < b) < c`, que compara um lógico com um número. Em vez de um erro confuso na execução, o parser recusa a forma e sugere `a < b e b < c`.
- **Parênteses não viram nós:** a forma da árvore já guarda a ordem de cálculo. Por isso a árvore é *abstrata*.
- **Posição do operador:** em `a + b`, o nó guarda a posição do `+`. É para lá que as mensagens de erro de execução vão apontar.
- **Descida recursiva nos comandos:** cada comando (`var`, `se`, `enquanto`, `para`, `função`...) tem uma função que lê os tokens na ordem da gramática, em [`internal/parser/statements.go`](internal/parser/statements.go). As expressões dentro deles usam o Pratt parser.
- **Chamada e índice como operadores:** `f(x)` e `lista[i]` são operadores infixos com a maior precedência. Por isso `-f(x)` é `-(f(x))`, e `fs[0](x)` chama a função guardada em `fs[0]`.
- **Atribuição é um comando, e não uma expressão:** `se x = 1 { }` é um erro de sintaxe com a dica "Para comparar, use '=='", e não um bug silencioso, como em C. Só variáveis e elementos (`x`, `lista[0]`) aceitam `=`.
- **Toda variável começa com um valor:** `var x` sozinho é um erro. Escreva `var x = nulo`.
- **`pare`, `continue` e `retorne` conferidos na análise:** `pare` fora de um laço e `retorne` fora de uma função são erros de sintaxe, e não erros de execução. O corpo de uma função é um contexto novo: um `pare` dentro de uma função não sai do laço que está em volta dela.
- **`função nome(...)` e `função(...)`:** a declaração com nome equivale a guardar uma função anônima numa variável. O nome fica guardado na árvore para as mensagens de erro.
- **Vírgula no fim e várias linhas:** listas, dicionários, argumentos e parâmetros aceitam uma vírgula depois do último item. Dicionários podem ocupar várias linhas: o parser descarta os `;` que o lexer insere entre os pares.
- **`{` no início de um comando abre um bloco:** um dicionário só aparece onde se espera um valor, como em `var d = {}`.
- **Vários erros por vez:** depois de um erro, o parser descarta o resto do comando e continua no seguinte. Assim, um erro não gera uma cascata de erros falsos. Para achar o fim do comando, o parser conta as chaves abertas: o `}` de um dicionário ou de uma função escrita no meio do comando não é confundido com o fim do bloco. Um erro dentro de um bloco fica contido nele. A lista para em 10 erros.

### Avaliador

- **Tree-walking:** o avaliador percorre a árvore e avalia cada nó recursivamente. Expressões devolvem valores; comandos devolvem um *fluxo*: seguir, `pare`, `continue` ou `retorne`. Esse fluxo sobe pela árvore até o laço ou a função que o trata, sem usar exceções nem pânico.
- **Erros em vez de surpresas:**
  - **Inteiros de 64 bits com conferência de estouro:** em Go, o maior inteiro mais 1 vira o menor negativo, em silêncio. No Caju, isso é um erro com a posição do operador. Decimais que passam do limite do `float64` também.
  - **`se` e `enquanto` só aceitam lógicos:** `se 0 { }` é um erro com a dica "Use uma comparação, como x != 0". `e`, `ou` e `não` também exigem lógicos.
  - **Tipos não se misturam em silêncio:** `"idade: " + 20` é um erro, e não `"idade: 20"`. Só inteiros e decimais se combinam: `1 + 2.5` é `3.5`.
- **Divisão como em Python:** `/` sempre dá decimal (`7 / 2` é `3.5`, `6 / 2` é `3.0`). `//` divide e arredonda para baixo, e não em direção ao zero como o `/` do Go: `-7 // 2` é `-4`. O resto `%` tem o sinal do divisor: `-7 % 2` é `1`. Assim, `a == (a // b) * b + a % b` vale sempre, e um teste confere essa identidade.
- **Igualdade entre tipos:** `1 == 1.0` é verdadeiro, mas `1 == "1"` é falso, e não um erro. Dois inteiros se comparam como inteiros, sem passar por `float64`, que não representa exatamente todo inteiro acima de 2⁵³.
- **Textos comparados pela ordem Unicode:** `"B" < "a"` e `"z" < "á"`. Uma comparação que respeite o português fica para depois.
- **Curto-circuito:** em `falso e x`, o `x` nem é avaliado.
- **Escopo de bloco:** cada `{ }` cria um ambiente ligado ao de fora. Uma variável declarada num bloco some no fim dele e pode esconder outra de mesmo nome. Cada volta de um laço tem um ambiente novo. Declarar o mesmo nome duas vezes no mesmo bloco é um erro, e atribuir a um nome não declarado também, com a dica `var x = ...`.
- **Decimais sempre com ponto:** `2.0`, e não `2`, para não se confundir com um inteiro. `0.1 + 0.2` aparece como `0.30000000000000004`, o valor real do `float64`.

### Funções e closures

- **Funções são valores:** podem ser guardadas em variáveis, passadas como argumento e devolvidas por outras funções. `função nome(...) { }` é uma declaração; `função(...) { }` é uma expressão.
- **Closures pelo ambiente de criação:** a função guarda o ambiente em que foi criada (`object.Function.Env`). Na chamada, o corpo roda num ambiente novo ligado a esse, e não ao de quem chamou. É o escopo léxico: uma função enxerga as variáveis de onde foi escrita, mesmo depois que esse bloco terminou. Por isso um contador criado por `contador()` guarda o próprio total, e dois contadores não se misturam.
- **Recursão:** a declaração guarda a função no ambiente atual, e esse mesmo ambiente é o `Env` dela. Assim, ela enxerga o próprio nome. A recursão mútua funciona desde que as duas funções sejam declaradas antes da primeira chamada. Não há *hoisting*: chamar uma função antes da linha que a declara é um erro, como em Python.
- **Limite de 10.000 chamadas aninhadas:** uma recursão sem condição de parada vira a mensagem "limite de 10000 chamadas aninhadas atingido", e não uma queda do programa. O Python usa 1.000; o Caju aceita mais, porque a pilha do Go cresce sob demanda.
- **Número de argumentos conferido:** "a função f espera 2 argumentos, mas recebeu 1". Uma função anônima guardada com `var dobro = função(x) { ... }` ganha o nome da variável nessas mensagens.
- **Ordem de avaliação fixa:** primeiro a expressão chamada, depois os argumentos, da esquerda para a direita.
- **Parâmetros e corpo no mesmo escopo:** `var x` no corpo de `função f(x)` é um erro de declaração repetida, e não uma variável nova que esconde o parâmetro.
- **Sem `retorne`, a função devolve `nulo`.**
- **Desempenho medido:** `go test ./internal/evaluator -bench Fibonacci -benchmem` calcula `fib(20)`, com 21.891 chamadas, em cerca de 8 ms, com 186 mil alocações. É a referência para otimizações futuras (veja [Limitações](#limitações-e-próximos-passos)).

### Coleções e funções nativas

- **Listas e dicionários são passados por referência**, como em Python: depois de `var b = a`, as duas variáveis são a mesma lista, e `adicione(b, 1)` também muda `a`. Copiar a cada atribuição seria mais seguro, mas lento e diferente das linguagens que o público do Caju vai encontrar depois.
- **Dicionários mantêm a ordem de inserção.** Um `map` do Go sozinho devolve as chaves em ordem aleatória, de propósito. O Caju guarda o `map`, para achar a chave rápido, e uma lista com a ordem, para que `escreva` e `chaves()` sempre mostrem o mesmo resultado.
- **Chaves podem ser inteiros, textos ou lógicos.** Decimais ficam de fora, porque `0.1 + 0.2` não é igual a `0.3`, e uma chave decimal seria um erro difícil de achar. Listas e dicionários também ficam de fora, porque podem mudar depois de guardados. `1` e `"1"` são chaves diferentes.
- **Índices negativos contam do fim:** `lista[-1]` é o último elemento. Fora dos limites, o erro diz quais índices valem.
- **Textos são indexados por caractere, e não por byte:** `"ação"[1]` é `"ç"`, e `tamanho("ação")` é 4. Em Go, `len("ação")` é 6, porque `ç` e `ã` ocupam dois bytes em UTF-8. Textos não podem ser alterados: `t[0] = "x"` é um erro.
- **`==` compara o conteúdo:** `[1, [2]] == [1, [2]]` é verdadeiro, e a ordem das chaves de um dicionário não importa. Uma lista que contém a si mesma não trava a comparação nem o `escreva`, que mostra `[...]`.
- **`para` percorre uma cópia:** listas, os caracteres de um texto ou as chaves de um dicionário. Adicionar à lista dentro do laço não o torna infinito. Cada volta tem um ambiente novo, então uma closure criada no corpo guarda o valor daquela volta (o Go só passou a fazer isso na versão 1.22).
- **Funções nativas são valores comuns:** `var t = tamanho` funciona, e um programa pode declarar `var tamanho = 3`, que esconde a nativa naquele escopo. Elas ficam fora do ambiente global, no próprio avaliador.
- **`escreva` e `leia` usam a saída e a entrada do avaliador**, e não `os.Stdout` direto. Nos testes, a saída é um buffer em memória; no playground, são mensagens para a página.
- **`intervalo()` tem limite de 10 milhões de elementos**, porque cria a lista inteira na memória. A quantidade é calculada com inteiros sem sinal (`uint64`), e não com `float64`: perto de 2⁶³, dois inteiros vizinhos viram o mesmo `float64`, e a conta dava errado. Os testes acharam esse bug.

### Mensagens de erro, REPL e arquivos

- **Apresentação separada da detecção:** o parser e o avaliador produzem só a posição e a mensagem. O pacote `diag` monta o texto: o cabeçalho, a linha com o `^`, a mensagem e o rastro. O terminal, o REPL e o playground usam o mesmo pacote.
- **O `^` acompanha tabulações:** antes da coluna do erro, cada tabulação da linha é copiada para a linha do `^`, e o resto vira espaço. Assim os dois avançam igual, qualquer que seja a largura da tabulação no terminal.
- **Erros no fim do arquivo apontam para o último caractere escrito.** Um `}` que falta é detectado no fim do arquivo, numa linha vazia. A mensagem aponta para o fim da última linha com código, que é onde o `}` deveria estar. Vários erros na mesma posição dividem um trecho só.
- **Rastro das chamadas:** quando um erro sobe por uma função, a chamada se acrescenta ao rastro (`RuntimeError.Trace`). Isso só custa algo quando há erro. Chamadas repetidas seguidas, como as de uma recursão, viram uma linha; acima de 10 linhas, o resto é resumido. Uma recursão infinita mostra 2 linhas, e não 10.000.
- **O REPL descobre sozinho quando a entrada continua:** a cada linha, ele analisa tudo o que foi digitado. Se o primeiro erro de sintaxe estiver exatamente no fim do texto, faltam linhas, e não há erro de verdade. Não é preciso contar chaves, e a regra vale para qualquer construção, como `1 +` ou `[1,`. Duas linhas em branco seguidas encerram uma entrada incompleta.
- **No REPL, as linhas são contadas desde o início da sessão** (`lexer.NewAt`, `parser.ParseEntry`), e as mensagens falam do "fim da entrada", e não do "fim do arquivo". Um erro numa função digitada antes mostra a linha em que ela foi escrita, com o texto daquela linha. Uma diferença do Python: um `senão` numa entrada separada não se junta ao `se` anterior, que já foi executado. No REPL, escreva `} senão {` na mesma linha.
- **`leia()` e o REPL leem do mesmo `bufio.Reader`.** Com dois buffers no mesmo terminal, um poderia guardar uma linha que era do outro.
- **A saída dos arquivos passa por um buffer:** sem ele, cada `escreva()` seria uma chamada ao sistema operacional. O `leia()` esvazia o buffer antes de esperar a resposta, para que a pergunta apareça, e o comando esvazia o buffer antes de mostrar um erro, para que a saída anterior venha antes da mensagem.

### Robustez: o que o fuzzing ensinou

- **Limite de aninhamento no parser (1.000 níveis)** de parênteses, listas, blocos ou operadores em sequência. O parser e o avaliador descem um nível da recursão do Go por nível do código. Com um milhão de `(`, a pilha passaria de 1 GB e o processo cairia com um erro fatal, que nem `recover()` segura. Ao passar do limite, o parser registra um único erro e para de ler, em vez de acumular um erro por nível aberto. O Python recusa mais de 200 parênteses aninhados.
- **Limites no avaliador** (`evaluator.Limits`): um texto tem no máximo 100 MB, e `intervalo()` cria no máximo 10 milhões de elementos. O limite de passos (voltas de laço mais chamadas de função) vem desligado. Os fuzzers o ligam, porque acham laços infinitos em segundos.
- **`==` sem recursão:** a comparação guarda numa pilha os pares de elementos que faltam comparar. Uma lista com milhões de níveis, criada por `l = [l]` num laço, estourava a pilha do Go. Um teste reduz a pilha para 1 MB com `debug.SetMaxStack` para garantir que isso não volte.
- **`escreva` de listas com limite:** depois de `a = [a, a]` repetido 30 vezes, a lista tem 31 objetos, mas o texto teria 2³⁰ cópias. A impressão para em 100 MB ou em 10.000 níveis e termina com `…`.
- **O texto da AST é código Caju válido:** `strconv.Quote` foi trocado por `ast.Quote`, que só usa os escapes do Caju. Um dicionário ou uma função anônima no começo de um comando ganham parênteses. É o que permite a ida e volta do `FuzzParser`.
- **No máximo 10 erros de sintaxe**, conferidos ao registrar cada erro. Antes, o limite só valia entre comandos, e o fuzzer achou um comando sozinho que gerava 11.
- **Linhas longas no trecho do erro** aparecem cortadas em 80 caracteres em volta da coluna. Um arquivo gerado por outro programa pode ter uma linha de megabytes.

### Playground e WebAssembly

- **Um Web Worker novo por execução:** o interpretador roda fora da thread da página, e **Parar** chama `worker.terminate()`. Um laço infinito não tem como ser interrompido de dentro do Go, mas o navegador sempre consegue encerrar um worker. Começar cada execução num worker novo também garante que nada sobre da anterior. A alternativa seria o avaliador perguntar a cada passo se deve parar, o que custa tempo em todo programa.
- **O módulo é compilado uma vez:** a página compila o `caju.wasm` (3 MB) ao abrir e manda o módulo pronto para cada worker. Criar um worker e instanciar o módulo leva milissegundos; compilar de novo levaria muito mais.
- **A saída vai em lotes** de 8 KB ou a cada 50 ms (`internal/playground`). Uma mensagem por `escreva()` travaria a página num laço. A página mostra no máximo 1 milhão de caracteres e interrompe a execução se o programa passar disso.
- **A lógica fica fora do código WebAssembly:** `cmd/caju-wasm` só liga o pacote `internal/playground` ao JavaScript. O pacote é testado no Go comum, a ponte é testada dentro do Node e o `worker.js` também roda no Node, com o `caju.wasm` de verdade (`tools/site`). Fica sem teste automático só a página (`app.js`).
- **`wasm_exec.js` conferido byte a byte:** ele é copiado do Go 1.27.5 sem alterações, e o gerador do site para com um erro se ele não for o do Go que está compilando (veja [`web/README.md`](web/README.md#origem-do-wasm_execjs)).
- **O link de compartilhar guarda o código depois do `#`**, codificado em Base64. Essa parte do endereço não é enviada ao servidor. O último código escrito também fica guardado no navegador (`localStorage`).

## Testes

```bash
go test ./...                                    # todos os testes
go test -cover ./...                             # com a cobertura de cada pacote
go test ./cmd/caju -update                       # regrava as saídas esperadas (.saida)
go test ./internal/parser -run '^$' -fuzz FuzzParser -fuzztime 1m
```

São três tipos de teste:

- **Testes de tabela** em cada pacote, um caso por linha, com a entrada e o resultado esperado.
- **Testes golden** em [`cmd/caju`](cmd/caju): os [exemplos](examples) e os programas de [`testdata/erros`](cmd/caju/testdata/erros) rodam, e a saída é comparada com os arquivos `.saida`.
- **Fuzzing**, com o fuzzer que vem no próprio `go test`. Ele parte de sementes (os exemplos e trechos de cada parte da gramática, em [`internal/fuzzseed`](internal/fuzzseed)) e as modifica milhões de vezes, procurando entradas que quebrem uma propriedade:

| Alvo | Pacote | Propriedade conferida |
| --- | --- | --- |
| `FuzzLexer` | `internal/lexer` | Termina, as posições só avançam, todo erro tem mensagem |
| `FuzzParser` | `internal/parser` | Não entra em pânico, no máximo 10 erros, e a ida e volta: `program.String()` analisa de novo e dá a mesma árvore |
| `FuzzEval` | `internal/evaluator` | Não entra em pânico, todo erro é um `RuntimeError` com posição |
| `FuzzReport` | `internal/diag` | Da análise até a mensagem formatada, todo relatório tem o trecho com o `^` |

Uma entrada que faz um fuzzer falhar fica guardada em `testdata/fuzz` e passa a rodar em todo `go test`, como teste de regressão. No Windows, use `-parallel 2`: cada processo do fuzzer reserva 100 MB em disco na pasta temporária.

A cobertura total passa de 96%. O que falta são, na maioria, os `default:` defensivos dos `switch`, que nenhuma entrada alcança.

## Integração contínua

A cada push na `main` e a cada pull request, o GitHub Actions:

- confere se o `go.mod` está organizado;
- roda o `go vet`;
- roda os testes com o detector de condições de corrida (`-race`), que precisa de cgo e de um compilador C e por isso só roda na CI;
- falha se a cobertura total cair abaixo de 95%;
- roda o golangci-lint;
- roda o `go vet` e os testes de [`cmd/caju-wasm`](cmd/caju-wasm) compilados para WebAssembly, dentro do Node, e confere a sintaxe dos arquivos JavaScript;
- roda cada fuzzer por 30 segundos, em paralelo. Se um falhar, o log mostra a entrada que causou a falha.

A cada push na `main`, outro workflow ([`pages.yml`](.github/workflows/pages.yml)) roda os testes, gera o site com `go run ./tools/site` e o publica no GitHub Pages.

## Limitações e próximos passos

O que o Caju ainda não tem, e caminhos possíveis:

- **Velocidade:** um avaliador de árvore é simples, mas lento. `fib(20)` leva cerca de 8 ms. Uma máquina virtual de bytecode seria o próximo passo natural.
- **Funções de texto:** não há `maiúsculas`, `separe` ou `junte`; o exemplo [`palavras`](examples/palavras.caju) separa as palavras à mão.
- **Comparação de textos pela ordem Unicode:** `"Z" < "a"` e `"z" < "á"`. Uma ordem que respeite o português precisaria de regras de colação.
- **Sem módulos:** um programa é um arquivo só, sem `importe`.
- **Sem tratamento de erros:** um erro de execução sempre encerra o programa; não há um `tente`/`capture`.
- **`intervalo()` cria a lista inteira na memória**, em vez de gerar os números sob demanda, como o `range` do Python.
- **O `^` das mensagens de erro pode desalinhar** em linhas com caracteres largos, como emojis.
- **No REPL, o `senão` precisa vir na mesma linha do `}`:** uma entrada nova não se junta ao `se` já executado.

## Como o projeto foi construído

Em 11 etapas pequenas, cada uma com testes, revisão e commits próprios:

- [x] 1. Estrutura do projeto e integração contínua
- [x] 2. Tokens e lexer
- [x] 3. AST e Pratt parser de expressões
- [x] 4. Parser de comandos
- [x] 5. Avaliador: valores, operadores, variáveis e controle de fluxo
- [x] 6. Funções, recursão e closures
- [x] 7. Listas, dicionários e funções nativas
- [x] 8. Mensagens de erro, REPL e execução de arquivos
- [x] 9. Fuzzing e cobertura de testes
- [x] 10. Playground no navegador com WebAssembly
- [x] 11. README final e revisão

## Licença

[MIT](LICENSE). O arquivo [`web/wasm_exec.js`](web/wasm_exec.js) vem do projeto Go e segue a licença BSD do Go, indicada no cabeçalho dele.
