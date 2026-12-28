package object

// Equal implementa o == do Caju.
//
//   - Números se comparam pelo valor, mesmo com tipos diferentes: 1 == 1.0.
//   - Listas e dicionários se comparam pelo conteúdo: [1, 2] == [1, 2].
//   - Funções só são iguais a elas mesmas.
//   - Valores de tipos diferentes nunca são iguais: 1 == "1" é falso, e não
//     um erro.
//
// A comparação não é recursiva: os pares de elementos que faltam comparar
// ficam numa pilha (pending). Uma versão recursiva desceria um nível da
// pilha do Go por nível da lista, e uma lista com milhões de níveis, como
// a criada por l = [l] num laço, derrubaria o processo com um estouro de
// pilha.
//
// seen guarda os pares já postos na pilha. Reencontrar um par não acrescenta
// nada: ou ele já está sendo comparado (uma lista que contém a si mesma), ou
// já foi. Isso também evita repetir trabalho quando a mesma sublista aparece
// em vários lugares, como depois de a = [a, a].
func Equal(a, b Object) bool {
	pending := [][2]Object{{a, b}}
	seen := map[[2]Object]bool{}
	for len(pending) > 0 {
		pair := pending[len(pending)-1]
		pending = pending[:len(pending)-1]
		children, ok := shallowEqual(pair[0], pair[1])
		if !ok {
			return false
		}
		for _, child := range children {
			if !seen[child] {
				seen[child] = true
				pending = append(pending, child)
			}
		}
	}
	return true
}

// shallowEqual compara a e b sem descer nos elementos: para coleções,
// confere o tipo e o tamanho e devolve os pares de elementos que ainda
// precisam ser iguais.
func shallowEqual(a, b Object) ([][2]Object, bool) {
	if ai, ok := a.(*Integer); ok {
		if bi, ok := b.(*Integer); ok {
			// Dois inteiros se comparam como inteiros: acima de 2^53, nem todo
			// inteiro cabe exatamente em um float64
			return nil, ai.Value == bi.Value
		}
	}
	if af, ok := toFloat(a); ok {
		bf, ok := toFloat(b)
		return nil, ok && af == bf
	}
	switch av := a.(type) {
	case *String:
		bv, ok := b.(*String)
		return nil, ok && av.Value == bv.Value
	case *List:
		bv, ok := b.(*List)
		if !ok || len(av.Elements) != len(bv.Elements) {
			return nil, false
		}
		if av == bv {
			return nil, true
		}
		children := make([][2]Object, len(av.Elements))
		for i := range av.Elements {
			children[i] = [2]Object{av.Elements[i], bv.Elements[i]}
		}
		return children, true
	case *Dict:
		bv, ok := b.(*Dict)
		if !ok || av.Len() != bv.Len() {
			return nil, false
		}
		if av == bv {
			return nil, true
		}
		// A ordem das chaves não importa para a igualdade, como em Python
		pairs := av.Pairs()
		children := make([][2]Object, 0, len(pairs))
		for _, pair := range pairs {
			other, ok := bv.Get(pair.Key)
			if !ok {
				return nil, false
			}
			children = append(children, [2]Object{pair.Value, other})
		}
		return children, true
	default:
		// Lógicos e nulo têm instâncias únicas (True, False, NULL), então
		// comparar os ponteiros basta. Uma função só é igual a ela mesma.
		return nil, a == b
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
