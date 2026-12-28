package evaluator

import (
	"math"

	"github.com/DevMacielJr/caju/internal/ast"
	"github.com/DevMacielJr/caju/internal/object"
	"github.com/DevMacielJr/caju/internal/token"
)

// evalInfix aplica um operador binário (exceto 'e' e 'ou', que têm
// curto-circuito). A escolha depende dos tipos dos dois lados:
//
//   - dois inteiros: aritmética de inteiros, com conferência de estouro;
//   - um inteiro e um decimal, ou dois decimais: aritmética de decimais;
//   - dois textos: + junta, e as comparações seguem a ordem dos caracteres;
//   - == e != valem para quaisquer tipos.
func evalInfix(e *ast.InfixExpression, left, right object.Object) (object.Object, error) {
	switch e.Operator {
	case token.Equal:
		return object.NativeBool(equal(left, right)), nil
	case token.NotEqual:
		return object.NativeBool(!equal(left, right)), nil
	default:
	}

	if l, ok := left.(*object.Integer); ok {
		if r, ok := right.(*object.Integer); ok {
			return evalIntegerInfix(e, l.Value, r.Value)
		}
	}
	if l, ok := toFloat(left); ok {
		if r, ok := toFloat(right); ok {
			return evalFloatInfix(e, l, r)
		}
	}
	if l, ok := left.(*object.String); ok {
		if r, ok := right.(*object.String); ok {
			return evalStringInfix(e, l.Value, r.Value)
		}
	}
	return nil, typeMismatch(e, left, right)
}

// toFloat converte inteiros e decimais em float64. Assim, 1 + 2.5 funciona.
func toFloat(obj object.Object) (float64, bool) {
	switch v := obj.(type) {
	case *object.Integer:
		return float64(v.Value), true
	case *object.Float:
		return v.Value, true
	default:
		return 0, false
	}
}

func evalIntegerInfix(e *ast.InfixExpression, a, b int64) (object.Object, error) {
	var result int64
	var err error
	switch e.Operator {
	case token.Plus:
		result, err = addInt(a, b)
	case token.Minus:
		result, err = subInt(a, b)
	case token.Star:
		result, err = mulInt(a, b)
	case token.Slash:
		// / sempre produz um decimal, como em Python: 7 / 2 é 3.5
		return evalFloatInfix(e, float64(a), float64(b))
	case token.DoubleSlash:
		result, err = floorDivInt(a, b)
	case token.Percent:
		result, err = floorModInt(a, b)
	case token.Less:
		return object.NativeBool(a < b), nil
	case token.LessEq:
		return object.NativeBool(a <= b), nil
	case token.Greater:
		return object.NativeBool(a > b), nil
	case token.GreaterEq:
		return object.NativeBool(a >= b), nil
	default:
		return nil, unknownOperator(e)
	}
	if err != nil {
		return nil, newError(e, "%s", err)
	}
	return &object.Integer{Value: result}, nil
}

func evalFloatInfix(e *ast.InfixExpression, a, b float64) (object.Object, error) {
	var result float64
	var err error
	switch e.Operator {
	case token.Plus:
		result = a + b
	case token.Minus:
		result = a - b
	case token.Star:
		result = a * b
	case token.Slash:
		if b == 0 {
			err = errDivisionByZero
		}
		result = a / b
	case token.DoubleSlash:
		result, err = floorDivFloat(a, b)
	case token.Percent:
		result, err = floorModFloat(a, b)
	case token.Less:
		return object.NativeBool(a < b), nil
	case token.LessEq:
		return object.NativeBool(a <= b), nil
	case token.Greater:
		return object.NativeBool(a > b), nil
	case token.GreaterEq:
		return object.NativeBool(a >= b), nil
	default:
		return nil, unknownOperator(e)
	}
	if err != nil {
		return nil, newError(e, "%s", err)
	}
	// Um decimal que passa de ~1.8e308 vira "infinito" no float64. Como com
	// os inteiros, é melhor avisar que continuar com um valor sem sentido.
	if math.IsInf(result, 0) || math.IsNaN(result) {
		return nil, newError(e, "o resultado passa do limite dos decimais")
	}
	return &object.Float{Value: result}, nil
}

func evalStringInfix(e *ast.InfixExpression, a, b string) (object.Object, error) {
	switch e.Operator {
	case token.Plus:
		return &object.String{Value: a + b}, nil
	// A comparação de strings do Go segue os bytes do UTF-8, que estão na
	// mesma ordem dos códigos Unicode: "B" < "a" e "z" < "á".
	case token.Less:
		return object.NativeBool(a < b), nil
	case token.LessEq:
		return object.NativeBool(a <= b), nil
	case token.Greater:
		return object.NativeBool(a > b), nil
	case token.GreaterEq:
		return object.NativeBool(a >= b), nil
	default:
		return nil, typeMismatch(e, &object.String{Value: a}, &object.String{Value: b})
	}
}

// equal implementa ==. Números se comparam pelo valor, mesmo com tipos
// diferentes: 1 == 1.0 é verdadeiro. Fora isso, valores de tipos diferentes
// nunca são iguais: 1 == "1" é falso, e não um erro.
func equal(left, right object.Object) bool {
	if l, ok := toFloat(left); ok {
		if r, ok := toFloat(right); ok {
			// Dois inteiros se comparam como inteiros: acima de 2^53, nem todo
			// inteiro cabe exatamente em um float64
			li, lok := left.(*object.Integer)
			ri, rok := right.(*object.Integer)
			if lok && rok {
				return li.Value == ri.Value
			}
			return l == r
		}
	}
	switch l := left.(type) {
	case *object.String:
		r, ok := right.(*object.String)
		return ok && l.Value == r.Value
	default:
		// Lógicos e nulo têm instâncias únicas (True, False, NULL), então
		// comparar os ponteiros basta. Uma função só é igual a ela mesma.
		return left == right
	}
}

// verbs descreve cada operador para as mensagens de erro, como em "não é
// possível somar texto e inteiro".
var verbs = map[token.Type]string{
	token.Plus:        "somar",
	token.Minus:       "subtrair",
	token.Star:        "multiplicar",
	token.Slash:       "dividir",
	token.DoubleSlash: "fazer a divisão inteira de",
	token.Percent:     "calcular o resto de",
}

func typeMismatch(e *ast.InfixExpression, left, right object.Object) *RuntimeError {
	if verb, ok := verbs[e.Operator]; ok {
		return newError(e, "não é possível %s %s e %s", verb, describeValue(left), describeValue(right))
	}
	return newError(e, "não é possível comparar %s e %s com '%s'",
		describeValue(left), describeValue(right), ast.OperatorText(e.Operator))
}

func unknownOperator(e *ast.InfixExpression) *RuntimeError {
	return newError(e, "operador desconhecido: %s", ast.OperatorText(e.Operator))
}
