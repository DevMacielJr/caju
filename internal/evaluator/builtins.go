package evaluator

import (
	"errors"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/DevMacielJr/caju/internal/object"
)

// builtinError é o erro de uma função nativa. O avaliador acrescenta a
// posição da chamada.
func builtinError(format string, args ...any) error {
	return fmt.Errorf(format, args...)
}

// newBuiltins cria as funções nativas. Elas são closures que usam ev, para
// que escreva() e leia() usem a saída e a entrada deste avaliador (nos
// testes, buffers em memória; no terminal, os do sistema).
func (ev *Evaluator) newBuiltins() map[string]*object.Builtin {
	builtins := map[string]*object.Builtin{}
	add := func(fn object.BuiltinFunction, names ...string) {
		b := &object.Builtin{Name: names[0], Fn: fn}
		for _, name := range names {
			builtins[name] = b
		}
	}

	add(ev.builtinWrite, "escreva")
	add(ev.builtinRead, "leia")
	add(builtinLen, "tamanho")
	add(builtinType, "tipo")
	add(builtinText, "texto")
	add(builtinInteger, "inteiro")
	add(builtinDecimal, "decimal")
	add(builtinAppend, "adicione")
	add(builtinRemove, "remova")
	add(builtinKeys, "chaves")
	add(ev.builtinRange, "intervalo")
	add(builtinContains, "contém", "contem")
	return builtins
}

// checkArgs confere o número de argumentos de uma função nativa.
func checkArgs(name string, args []object.Object, minArgs, maxArgs int) error {
	if len(args) >= minArgs && len(args) <= maxArgs {
		return nil
	}
	expected := plural(minArgs, "argumento", "argumentos")
	if minArgs != maxArgs {
		expected = fmt.Sprintf("de %d a %d argumentos", minArgs, maxArgs)
	}
	return builtinError("%s espera %s, mas recebeu %d", name, expected, len(args))
}

// escreva(valores...) mostra os valores separados por espaço e pula a
// linha. Textos aparecem sem aspas.
func (ev *Evaluator) builtinWrite(args []object.Object) (object.Object, error) {
	parts := make([]string, len(args))
	for i, arg := range args {
		parts[i] = arg.Inspect()
	}
	if _, err := io.WriteString(ev.out, strings.Join(parts, " ")+"\n"); err != nil {
		return nil, builtinError("escreva não conseguiu escrever na saída: %v", err)
	}
	return object.NULL, nil
}

// leia(mensagem) mostra a mensagem, sem pular a linha, e devolve a linha
// digitada, sem a quebra de linha. No fim da entrada, devolve nulo.
func (ev *Evaluator) builtinRead(args []object.Object) (object.Object, error) {
	if err := checkArgs("leia", args, 0, 1); err != nil {
		return nil, err
	}
	if len(args) == 1 {
		if _, err := io.WriteString(ev.out, args[0].Inspect()); err != nil {
			return nil, builtinError("leia não conseguiu escrever na saída: %v", err)
		}
	}
	// Com a saída num buffer, a mensagem só apareceria depois da resposta
	if f, ok := ev.out.(interface{ Flush() error }); ok {
		if err := f.Flush(); err != nil {
			return nil, builtinError("leia não conseguiu escrever na saída: %v", err)
		}
	}
	line, err := ev.in.ReadString('\n')
	if errors.Is(err, io.EOF) && line == "" {
		return object.NULL, nil
	}
	if err != nil && !errors.Is(err, io.EOF) {
		return nil, builtinError("leia não conseguiu ler a entrada: %v", err)
	}
	return &object.String{Value: strings.TrimRight(line, "\r\n")}, nil
}

// tamanho(x): caracteres de um texto, elementos de uma lista ou pares de um
// dicionário.
func builtinLen(args []object.Object) (object.Object, error) {
	if err := checkArgs("tamanho", args, 1, 1); err != nil {
		return nil, err
	}
	switch v := args[0].(type) {
	case *object.String:
		return &object.Integer{Value: int64(utf8.RuneCountInString(v.Value))}, nil
	case *object.List:
		return &object.Integer{Value: int64(len(v.Elements))}, nil
	case *object.Dict:
		return &object.Integer{Value: int64(v.Len())}, nil
	default:
		return nil, builtinError("tamanho vale para textos, listas e dicionários, mas recebeu %s",
			describeValue(args[0]))
	}
}

// tipo(x) devolve o nome do tipo: "inteiro", "texto", "lista"...
func builtinType(args []object.Object) (object.Object, error) {
	if err := checkArgs("tipo", args, 1, 1); err != nil {
		return nil, err
	}
	return &object.String{Value: string(args[0].Type())}, nil
}

// texto(x) converte qualquer valor em texto, como escreva() o mostraria.
func builtinText(args []object.Object) (object.Object, error) {
	if err := checkArgs("texto", args, 1, 1); err != nil {
		return nil, err
	}
	if s, ok := args[0].(*object.String); ok {
		return s, nil
	}
	return &object.String{Value: args[0].Inspect()}, nil
}

// inteiro(x) converte um texto ou decimal em inteiro. Um decimal perde a
// parte fracionária, arredondando em direção ao zero: inteiro(-2.7) é -2.
func builtinInteger(args []object.Object) (object.Object, error) {
	if err := checkArgs("inteiro", args, 1, 1); err != nil {
		return nil, err
	}
	switch v := args[0].(type) {
	case *object.Integer:
		return v, nil
	case *object.Float:
		// 2^63 é o primeiro decimal que não cabe em um inteiro de 64 bits
		if v.Value >= math.Exp2(63) || v.Value < -math.Exp2(63) {
			return nil, builtinError("o decimal %s é grande demais para virar inteiro", v.Inspect())
		}
		return &object.Integer{Value: int64(math.Trunc(v.Value))}, nil
	case *object.String:
		n, err := strconv.ParseInt(strings.TrimSpace(v.Value), 10, 64)
		if errors.Is(err, strconv.ErrRange) {
			return nil, builtinError("o número %q é grande demais para um inteiro", v.Value)
		}
		if err != nil {
			return nil, builtinError("não é possível converter o texto %q em inteiro", v.Value)
		}
		return &object.Integer{Value: n}, nil
	default:
		return nil, builtinError("inteiro converte textos e decimais, mas recebeu %s",
			describeValue(args[0]))
	}
}

// decimal(x) converte um texto ou inteiro em decimal.
func builtinDecimal(args []object.Object) (object.Object, error) {
	if err := checkArgs("decimal", args, 1, 1); err != nil {
		return nil, err
	}
	switch v := args[0].(type) {
	case *object.Float:
		return v, nil
	case *object.Integer:
		return &object.Float{Value: float64(v.Value)}, nil
	case *object.String:
		s := strings.TrimSpace(v.Value)
		// strconv.ParseFloat também aceita "inf", "NaN" e números em
		// hexadecimal, como "0x1p3". O Caju só aceita a forma comum:
		// sinal, dígitos, ponto e, opcionalmente, um expoente (1.5e3)
		if s == "" || strings.Trim(s, "0123456789+-.eE") != "" {
			return nil, builtinError("não é possível converter o texto %q em decimal", v.Value)
		}
		f, err := strconv.ParseFloat(s, 64)
		if errors.Is(err, strconv.ErrRange) {
			return nil, builtinError("o número %q é grande demais para um decimal", v.Value)
		}
		if err != nil {
			return nil, builtinError("não é possível converter o texto %q em decimal", v.Value)
		}
		return &object.Float{Value: f}, nil
	default:
		return nil, builtinError("decimal converte textos e inteiros, mas recebeu %s",
			describeValue(args[0]))
	}
}

// adicione(lista, valor) acrescenta o valor no fim da lista. Muda a própria
// lista, então quem tiver outra referência a ela vê a mudança.
func builtinAppend(args []object.Object) (object.Object, error) {
	if err := checkArgs("adicione", args, 2, 2); err != nil {
		return nil, err
	}
	list, ok := args[0].(*object.List)
	if !ok {
		return nil, builtinError("adicione espera uma lista como primeiro argumento, mas recebeu %s",
			describeValue(args[0]))
	}
	list.Elements = append(list.Elements, args[1])
	return object.NULL, nil
}

// remova(lista, índice) remove e devolve o elemento da posição.
// remova(dicionário, chave) remove a chave e devolve o valor que ela tinha.
func builtinRemove(args []object.Object) (object.Object, error) {
	if err := checkArgs("remova", args, 2, 2); err != nil {
		return nil, err
	}
	switch coll := args[0].(type) {
	case *object.List:
		idx, ok := args[1].(*object.Integer)
		if !ok {
			return nil, builtinError("remova espera um índice inteiro, mas recebeu %s",
				describeValue(args[1]))
		}
		i, err := normalizeIndex(idx.Value, len(coll.Elements))
		if err != nil {
			return nil, err
		}
		removed := coll.Elements[i]
		coll.Elements = append(coll.Elements[:i], coll.Elements[i+1:]...)
		return removed, nil
	case *object.Dict:
		key, ok := args[1].(object.Hashable)
		if !ok {
			return nil, builtinError("%s não pode ser chave de dicionário", describeValue(args[1]))
		}
		value, ok := coll.Delete(key)
		if !ok {
			return nil, builtinError("a chave %s não existe no dicionário", object.Repr(args[1]))
		}
		return value, nil
	default:
		return nil, builtinError("remova vale para listas e dicionários, mas recebeu %s",
			describeValue(args[0]))
	}
}

// chaves(dicionário) devolve uma lista nova com as chaves, na ordem de
// inserção.
func builtinKeys(args []object.Object) (object.Object, error) {
	if err := checkArgs("chaves", args, 1, 1); err != nil {
		return nil, err
	}
	dict, ok := args[0].(*object.Dict)
	if !ok {
		return nil, builtinError("chaves espera um dicionário, mas recebeu %s", describeValue(args[0]))
	}
	pairs := dict.Pairs()
	keys := make([]object.Object, len(pairs))
	for i, p := range pairs {
		keys[i] = p.Key
	}
	return &object.List{Elements: keys}, nil
}

// intervalo(fim), intervalo(início, fim) ou intervalo(início, fim, passo)
// devolve a lista de inteiros de início até fim, sem incluir o fim, como o
// range do Python: intervalo(3) é [0, 1, 2].
//
// A lista inteira fica na memória, por isso o tamanho tem limite
// (Limits.MaxRangeSize): sem ele, intervalo(0, 9000000000000000000)
// esgotaria a memória.
func (ev *Evaluator) builtinRange(args []object.Object) (object.Object, error) {
	if err := checkArgs("intervalo", args, 1, 3); err != nil {
		return nil, err
	}
	nums := make([]int64, len(args))
	for i, arg := range args {
		n, ok := arg.(*object.Integer)
		if !ok {
			return nil, builtinError("intervalo espera inteiros, mas o argumento %d é %s",
				i+1, describeValue(arg))
		}
		nums[i] = n.Value
	}
	start, end, step := int64(0), nums[0], int64(1)
	if len(nums) >= 2 {
		start, end = nums[0], nums[1]
	}
	if len(nums) == 3 {
		step = nums[2]
	}
	if step == 0 {
		return nil, builtinError("o passo do intervalo não pode ser zero")
	}

	count := rangeCount(start, end, step)
	if count == 0 {
		return &object.List{}, nil
	}
	if limit := ev.limits.MaxRangeSize; limit > 0 && count > uint64(limit) {
		return nil, builtinError("o intervalo teria %d elementos; o limite é %d", count, limit)
	}
	elements := make([]object.Object, count)
	value := start
	for i := range elements {
		elements[i] = &object.Integer{Value: value}
		// Na última volta, value + step pode passar do limite e dar a volta
		// (em Go, a soma de inteiros com sinal "dá a volta" sem erro), mas
		// esse valor nunca é usado
		value += step
	}
	return &object.List{Elements: elements}, nil
}

// contém(coleção, valor): se a lista tem o valor, se o dicionário tem a
// chave ou se o texto tem o trecho.
func builtinContains(args []object.Object) (object.Object, error) {
	if err := checkArgs("contém", args, 2, 2); err != nil {
		return nil, err
	}
	switch coll := args[0].(type) {
	case *object.List:
		for _, e := range coll.Elements {
			if object.Equal(e, args[1]) {
				return object.True, nil
			}
		}
		return object.False, nil
	case *object.Dict:
		key, ok := args[1].(object.Hashable)
		if !ok {
			return object.False, nil
		}
		_, found := coll.Get(key)
		return object.NativeBool(found), nil
	case *object.String:
		sub, ok := args[1].(*object.String)
		if !ok {
			return nil, builtinError("contém em um texto procura outro texto, mas recebeu %s",
				describeValue(args[1]))
		}
		return object.NativeBool(strings.Contains(coll.Value, sub.Value)), nil
	default:
		return nil, builtinError("contém vale para listas, dicionários e textos, mas recebeu %s",
			describeValue(args[0]))
	}
}

// rangeCount calcula quantos elementos intervalo(início, fim, passo) tem.
//
// A conta é feita com uint64, e não com float64: um float64 só guarda
// inteiros exatos até 2^53, então perto do limite dos inteiros
// (9223372036854775807) dois números vizinhos viram o mesmo decimal, e a
// contagem sairia errada. E fim - início pode não caber em um int64 (de
// -2^63 a 2^63 - 1, a distância é 2^64 - 1), mas sempre cabe em um uint64.
func rangeCount(start, end, step int64) uint64 {
	var distance, stride uint64
	switch {
	case step > 0 && start < end:
		distance = uint64(end) - uint64(start)
		stride = uint64(step)
	case step < 0 && start > end:
		distance = uint64(start) - uint64(end)
		// -step não cabe em int64 se step = -2^63; em uint64, cabe
		stride = uint64(-(step + 1)) + 1
	default:
		return 0
	}
	// Arredonda para cima: de 0 a 10 de 3 em 3 são 4 elementos (0, 3, 6, 9)
	return (distance-1)/stride + 1
}

// normalizeIndex converte um índice, que pode ser negativo, em uma posição
// válida de uma coleção de tamanho n.
func normalizeIndex(index int64, n int) (int, error) {
	if n == 0 {
		return 0, builtinError("índice %d fora dos limites: a coleção está vazia", index)
	}
	i := index
	if i < 0 {
		i += int64(n)
	}
	if i < 0 || i >= int64(n) {
		return 0, builtinError("índice %d fora dos limites: o tamanho é %d, "+
			"então os índices vão de 0 a %d (ou de -%d a -1)", index, n, n-1, n)
	}
	return int(i), nil
}
