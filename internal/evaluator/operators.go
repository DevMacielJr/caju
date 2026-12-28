package evaluator

import (
	"errors"
	"math"
)

// Erros da aritmética de inteiros. O avaliador os transforma em mensagens
// com a posição do operador.
var (
	errDivisionByZero = errors.New("divisão por zero")
	errIntOverflow    = errors.New("o resultado passa do limite dos inteiros " +
		"(de -9223372036854775808 a 9223372036854775807)")
)

// Os inteiros do Caju têm 64 bits. Em Go, uma soma que passa do limite
// "dá a volta" em silêncio: o maior inteiro mais 1 vira o menor negativo.
// Um erro claro é melhor que um resultado errado, então as operações abaixo
// conferem o estouro.

func addInt(a, b int64) (int64, error) {
	c := a + b
	// Só há estouro se os dois têm o mesmo sinal e o resultado tem o outro
	if (a > 0 && b > 0 && c < 0) || (a < 0 && b < 0 && c >= 0) {
		return 0, errIntOverflow
	}
	return c, nil
}

func subInt(a, b int64) (int64, error) {
	c := a - b
	if (a >= 0 && b < 0 && c < 0) || (a < 0 && b > 0 && c >= 0) {
		return 0, errIntOverflow
	}
	return c, nil
}

func mulInt(a, b int64) (int64, error) {
	if a == 0 || b == 0 {
		return 0, nil
	}
	c := a * b
	// Se não houve estouro, dividir o resultado por b devolve a. O menor
	// inteiro vezes -1 é um caso à parte, porque essa divisão também estoura.
	if c/b != a || (a == -1 && b == math.MinInt64) || (b == -1 && a == math.MinInt64) {
		return 0, errIntOverflow
	}
	return c, nil
}

// floorDivInt é o // do Caju: divide e arredonda para baixo, como em Python.
// O / do Go arredonda em direção ao zero, então -7 / 2 é -3 em Go, mas
// -7 // 2 é -4 no Caju. Arredondar para baixo mantém a regra
// a == (a // b) * b + a % b com o resto sempre do sinal de b.
func floorDivInt(a, b int64) (int64, error) {
	if b == 0 {
		return 0, errDivisionByZero
	}
	if a == math.MinInt64 && b == -1 {
		return 0, errIntOverflow
	}
	q := a / b
	if a%b != 0 && (a < 0) != (b < 0) {
		q--
	}
	return q, nil
}

// floorModInt é o % do Caju: o resto tem o sinal do divisor, como em
// Python. -7 % 2 é 1, e 7 % -2 é -1.
func floorModInt(a, b int64) (int64, error) {
	if b == 0 {
		return 0, errDivisionByZero
	}
	r := a % b
	if r != 0 && (r < 0) != (b < 0) {
		r += b
	}
	return r, nil
}

func floorDivFloat(a, b float64) (float64, error) {
	if b == 0 {
		return 0, errDivisionByZero
	}
	return math.Floor(a / b), nil
}

func floorModFloat(a, b float64) (float64, error) {
	if b == 0 {
		return 0, errDivisionByZero
	}
	r := math.Mod(a, b)
	if r != 0 && (r < 0) != (b < 0) {
		r += b
	}
	return r, nil
}
