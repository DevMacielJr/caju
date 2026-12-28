package evaluator

import (
	"errors"
	"math"
	"testing"
)

func TestIntegerArithmetic(t *testing.T) {
	const maxInt, minInt = math.MaxInt64, math.MinInt64
	tests := []struct {
		name string
		fn   func(a, b int64) (int64, error)
		a, b int64
		want int64
		err  error
	}{
		{"soma", addInt, 2, 3, 5, nil},
		{"soma no limite", addInt, maxInt - 1, 1, maxInt, nil},
		{"soma estoura", addInt, maxInt, 1, 0, errIntOverflow},
		{"soma negativa estoura", addInt, minInt, -1, 0, errIntOverflow},
		{"soma de sinais opostos nunca estoura", addInt, maxInt, minInt, -1, nil},

		{"subtração", subInt, 2, 5, -3, nil},
		{"subtração estoura", subInt, minInt, 1, 0, errIntOverflow},
		{"subtração de negativo estoura", subInt, maxInt, -1, 0, errIntOverflow},
		{"zero menos o menor estoura", subInt, 0, minInt, 0, errIntOverflow},

		{"multiplicação", mulInt, -4, 5, -20, nil},
		{"multiplicação por zero", mulInt, maxInt, 0, 0, nil},
		{"multiplicação estoura", mulInt, maxInt/2 + 1, 2, 0, errIntOverflow},
		{"menor vezes -1 estoura", mulInt, minInt, -1, 0, errIntOverflow},
		{"-1 vezes menor estoura", mulInt, -1, minInt, 0, errIntOverflow},
		{"menor vezes 1", mulInt, minInt, 1, minInt, nil},

		// Divisão inteira arredonda para baixo, como em Python
		{"7 // 2", floorDivInt, 7, 2, 3, nil},
		{"-7 // 2", floorDivInt, -7, 2, -4, nil},
		{"7 // -2", floorDivInt, 7, -2, -4, nil},
		{"-7 // -2", floorDivInt, -7, -2, 3, nil},
		{"-8 // 2 exato", floorDivInt, -8, 2, -4, nil},
		{"divisão inteira por zero", floorDivInt, 1, 0, 0, errDivisionByZero},
		{"menor // -1 estoura", floorDivInt, minInt, -1, 0, errIntOverflow},

		// O resto tem o sinal do divisor
		{"7 % 3", floorModInt, 7, 3, 1, nil},
		{"-7 % 3", floorModInt, -7, 3, 2, nil},
		{"7 % -3", floorModInt, 7, -3, -2, nil},
		{"-7 % -3", floorModInt, -7, -3, -1, nil},
		{"-6 % 3 exato", floorModInt, -6, 3, 0, nil},
		{"resto por zero", floorModInt, 1, 0, 0, errDivisionByZero},
		{"menor % -1", floorModInt, minInt, -1, 0, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.fn(tt.a, tt.b)
			if !errors.Is(err, tt.err) {
				t.Fatalf("esperava o erro %v, recebeu %v", tt.err, err)
			}
			if err == nil && got != tt.want {
				t.Errorf("esperava %d, recebeu %d", tt.want, got)
			}
		})
	}
}

// Para inteiros, a // b e a % b sempre satisfazem a == (a // b) * b + a % b
func TestFloorDivisionIdentity(t *testing.T) {
	for a := int64(-20); a <= 20; a++ {
		for b := int64(-7); b <= 7; b++ {
			if b == 0 {
				continue
			}
			q, _ := floorDivInt(a, b)
			r, _ := floorModInt(a, b)
			if q*b+r != a {
				t.Errorf("%d // %d = %d e %d %% %d = %d não satisfazem a identidade", a, b, q, a, b, r)
			}
			if r != 0 && (r < 0) != (b < 0) {
				t.Errorf("%d %% %d = %d deveria ter o sinal do divisor", a, b, r)
			}
		}
	}
}

func TestFloatFloorOperations(t *testing.T) {
	tests := []struct {
		name string
		fn   func(a, b float64) (float64, error)
		a, b float64
		want float64
		err  error
	}{
		{"7.5 // 2", floorDivFloat, 7.5, 2, 3, nil},
		{"-7.5 // 2", floorDivFloat, -7.5, 2, -4, nil},
		{"divisão por zero", floorDivFloat, 1, 0, 0, errDivisionByZero},
		{"7.5 % 2", floorModFloat, 7.5, 2, 1.5, nil},
		{"-7.5 % 2", floorModFloat, -7.5, 2, 0.5, nil},
		{"7.5 % -2", floorModFloat, 7.5, -2, -0.5, nil},
		{"resto por zero", floorModFloat, 1, 0, 0, errDivisionByZero},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.fn(tt.a, tt.b)
			if !errors.Is(err, tt.err) {
				t.Fatalf("esperava o erro %v, recebeu %v", tt.err, err)
			}
			if err == nil && got != tt.want {
				t.Errorf("esperava %v, recebeu %v", tt.want, got)
			}
		})
	}
}
