package object

// Equal implementa o == do Caju.
//
//   - Números se comparam pelo valor, mesmo com tipos diferentes: 1 == 1.0.
//   - Listas e dicionários se comparam pelo conteúdo: [1, 2] == [1, 2].
//   - Funções só são iguais a elas mesmas.
//   - Valores de tipos diferentes nunca são iguais: 1 == "1" é falso, e não
//     um erro.
func Equal(a, b Object) bool {
	return equal(a, b, map[[2]Object]bool{})
}

// comparing guarda os pares de coleções que já estão sendo comparados. Se
// uma lista contém a si mesma, a comparação voltaria ao mesmo par para
// sempre; ao reencontrar um par, ele é considerado igual, e as outras
// partes da comparação decidem o resultado.
func equal(a, b Object, comparing map[[2]Object]bool) bool {
	if ai, ok := a.(*Integer); ok {
		if bi, ok := b.(*Integer); ok {
			// Dois inteiros se comparam como inteiros: acima de 2^53, nem todo
			// inteiro cabe exatamente em um float64
			return ai.Value == bi.Value
		}
	}
	if af, ok := toFloat(a); ok {
		bf, ok := toFloat(b)
		return ok && af == bf
	}

	switch av := a.(type) {
	case *String:
		bv, ok := b.(*String)
		return ok && av.Value == bv.Value
	case *List:
		bv, ok := b.(*List)
		if !ok || len(av.Elements) != len(bv.Elements) {
			return false
		}
		if av == bv || comparing[[2]Object{a, b}] {
			return true
		}
		comparing[[2]Object{a, b}] = true
		for i := range av.Elements {
			if !equal(av.Elements[i], bv.Elements[i], comparing) {
				return false
			}
		}
		return true
	case *Dict:
		bv, ok := b.(*Dict)
		if !ok || av.Len() != bv.Len() {
			return false
		}
		if av == bv || comparing[[2]Object{a, b}] {
			return true
		}
		comparing[[2]Object{a, b}] = true
		// A ordem das chaves não importa para a igualdade, como em Python
		for _, pair := range av.Pairs() {
			other, ok := bv.Get(pair.Key)
			if !ok || !equal(pair.Value, other, comparing) {
				return false
			}
		}
		return true
	default:
		// Lógicos e nulo têm instâncias únicas (True, False, NULL), então
		// comparar os ponteiros basta. Uma função só é igual a ela mesma.
		return a == b
	}
}

func toFloat(obj Object) (float64, bool) {
	switch v := obj.(type) {
	case *Integer:
		return float64(v.Value), true
	case *Float:
		return v.Value, true
	default:
		return 0, false
	}
}
