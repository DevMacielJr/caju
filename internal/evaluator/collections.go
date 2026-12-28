package evaluator

import (
	"github.com/DevMacielJr/caju/internal/ast"
	"github.com/DevMacielJr/caju/internal/object"
)

func (ev *Evaluator) evalList(lit *ast.ListLiteral, env *object.Environment) (object.Object, error) {
	elements := make([]object.Object, len(lit.Elements))
	for i, e := range lit.Elements {
		value, err := ev.evalExpression(e, env)
		if err != nil {
			return nil, err
		}
		elements[i] = value
	}
	return &object.List{Elements: elements}, nil
}

// evalDict avalia {chave: valor, ...}. Uma chave repetida fica com o último
// valor, como em Python.
func (ev *Evaluator) evalDict(lit *ast.DictLiteral, env *object.Environment) (object.Object, error) {
	dict := object.NewDict()
	for _, pair := range lit.Pairs {
		keyObj, err := ev.evalExpression(pair.Key, env)
		if err != nil {
			return nil, err
		}
		key, err := asKey(pair.Key, keyObj)
		if err != nil {
			return nil, err
		}
		value, err := ev.evalExpression(pair.Value, env)
		if err != nil {
			return nil, err
		}
		dict.Set(key, value)
	}
	return dict, nil
}

// asKey confere se o valor pode ser chave de dicionário.
func asKey(node ast.Node, obj object.Object) (object.Hashable, error) {
	key, ok := obj.(object.Hashable)
	if !ok {
		return nil, newError(node, "%s não pode ser chave de dicionário. "+
			"Use inteiro, texto ou lógico", describeValue(obj))
	}
	return key, nil
}

func (ev *Evaluator) evalIndex(e *ast.IndexExpression, env *object.Environment) (object.Object, error) {
	left, err := ev.evalExpression(e.Left, env)
	if err != nil {
		return nil, err
	}
	index, err := ev.evalExpression(e.Index, env)
	if err != nil {
		return nil, err
	}

	switch coll := left.(type) {
	case *object.List:
		i, err := listIndex(e, index, len(coll.Elements))
		if err != nil {
			return nil, err
		}
		return coll.Elements[i], nil
	case *object.String:
		// O índice conta caracteres, e não bytes: "ação"[1] é "ç"
		chars := []rune(coll.Value)
		i, err := listIndex(e, index, len(chars))
		if err != nil {
			return nil, err
		}
		return &object.String{Value: string(chars[i])}, nil
	case *object.Dict:
		key, err := asKey(e.Index, index)
		if err != nil {
			return nil, err
		}
		value, ok := coll.Get(key)
		if !ok {
			return nil, newError(e, "a chave %s não existe no dicionário. "+
				"Use contém(dicionário, chave) para conferir antes", object.Repr(index))
		}
		return value, nil
	default:
		return nil, newError(e, "não é possível acessar um índice de %s. "+
			"Índices valem para listas, textos e dicionários", describeValue(left))
	}
}

// listIndex confere o índice de uma lista ou texto de tamanho n e devolve a
// posição real. Índices negativos contam a partir do fim, como em Python:
// -1 é o último elemento.
func listIndex(e *ast.IndexExpression, index object.Object, n int) (int, error) {
	idx, ok := index.(*object.Integer)
	if !ok {
		return 0, newError(e.Index, "o índice deve ser um inteiro, mas é %s", describeValue(index))
	}
	i, err := normalizeIndex(idx.Value, n)
	if err != nil {
		return 0, newError(e, "%s", err)
	}
	return i, nil
}

// execIndexAssign executa lista[i] = valor e dicionário[chave] = valor.
func (ev *Evaluator) execIndexAssign(target *ast.IndexExpression, valueExpr ast.Expression,
	env *object.Environment) error {
	left, err := ev.evalExpression(target.Left, env)
	if err != nil {
		return err
	}
	index, err := ev.evalExpression(target.Index, env)
	if err != nil {
		return err
	}
	value, err := ev.evalExpression(valueExpr, env)
	if err != nil {
		return err
	}

	switch coll := left.(type) {
	case *object.List:
		i, err := listIndex(target, index, len(coll.Elements))
		if err != nil {
			return err
		}
		coll.Elements[i] = value
		return nil
	case *object.Dict:
		key, err := asKey(target.Index, index)
		if err != nil {
			return err
		}
		coll.Set(key, value)
		return nil
	case *object.String:
		return newError(target, "textos não podem ser alterados. "+
			"Para mudar um texto, crie outro, como t = \"novo\" + t")
	default:
		return newError(target, "não é possível atribuir a um índice de %s", describeValue(left))
	}
}

// execFor executa para item em coleção { ... }.
//
// A coleção é copiada antes da primeira volta: adicionar ou remover
// elementos no corpo não muda as voltas que faltam, e um laço que adiciona
// à própria lista não fica infinito. Cada volta tem um ambiente novo com a
// variável, então closures criadas no corpo guardam o valor daquela volta.
func (ev *Evaluator) execFor(s *ast.ForStatement, env *object.Environment) (flow, object.Object, error) {
	iterable, err := ev.evalExpression(s.Iterable, env)
	if err != nil {
		return flowNormal, nil, err
	}

	var items []object.Object
	switch coll := iterable.(type) {
	case *object.List:
		items = append([]object.Object(nil), coll.Elements...)
	case *object.String:
		for _, r := range coll.Value {
			items = append(items, &object.String{Value: string(r)})
		}
	case *object.Dict:
		// Percorre as chaves, na ordem de inserção
		for _, pair := range coll.Pairs() {
			items = append(items, pair.Key)
		}
	default:
		return flowNormal, nil, newError(s.Iterable, "'para' percorre listas, textos e dicionários, "+
			"mas o valor é %s. Para contar, use intervalo(), como em: para i em intervalo(10)",
			describeValue(iterable))
	}

	for _, item := range items {
		if err := ev.step(s); err != nil {
			return flowNormal, nil, err
		}
		loopEnv := object.NewEnclosed(env)
		loopEnv.Define(s.Variable.Name, item)
		f, value, err := ev.execBlock(s.Body, loopEnv)
		if err != nil {
			return flowNormal, nil, err
		}
		switch f {
		case flowBreak:
			return flowNormal, nil, nil
		case flowReturn:
			return f, value, nil
		case flowNormal, flowContinue:
		}
	}
	return flowNormal, nil, nil
}
