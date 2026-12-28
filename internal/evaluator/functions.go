package evaluator

import (
	"strconv"

	"github.com/DevMacielJr/caju/internal/ast"
	"github.com/DevMacielJr/caju/internal/object"
)

// MaxCallDepth limita as chamadas aninhadas, como uma recursão que nunca
// termina. Sem o limite, cada chamada consumiria mais memória até o
// programa inteiro cair; com ele, o usuário recebe uma mensagem clara.
// Python usa 1.000 por padrão; o Caju aceita bem mais, porque a pilha do Go
// cresce sob demanda.
const MaxCallDepth = 10_000

// newFunction cria o valor de uma função. Ela guarda env, o ambiente onde
// foi criada: é o que permite as closures.
func newFunction(lit *ast.FunctionLiteral, env *object.Environment) *object.Function {
	return &object.Function{
		Parameters: lit.Parameters,
		Body:       lit.Body,
		Env:        env,
		Name:       lit.Name,
	}
}

// execFunctionStatement executa função nome(...) { }. A função é guardada
// no ambiente atual, e o Env dela é esse mesmo ambiente. Por isso ela
// enxerga o próprio nome e pode chamar a si mesma (recursão).
func (ev *Evaluator) execFunctionStatement(s *ast.FunctionStatement, env *object.Environment) error {
	fn := newFunction(s.Function, env)
	if !env.Define(s.Name.Name, fn) {
		return newError(s.Name, "o nome '%s' já foi declarado neste bloco", s.Name.Name)
	}
	return nil
}

// evalCall avalia f(a, b). A ordem é fixa: primeiro a expressão chamada,
// depois os argumentos, da esquerda para a direita.
func (ev *Evaluator) evalCall(call *ast.CallExpression, env *object.Environment) (object.Object, error) {
	callee, err := ev.evalExpression(call.Function, env)
	if err != nil {
		return nil, err
	}
	args := make([]object.Object, len(call.Arguments))
	for i, argExpr := range call.Arguments {
		if args[i], err = ev.evalExpression(argExpr, env); err != nil {
			return nil, err
		}
	}

	switch fn := callee.(type) {
	case *object.Function:
		return ev.applyFunction(call, fn, args)
	case *object.Builtin:
		result, err := fn.Fn(args)
		if err != nil {
			return nil, newError(call, "%s", err)
		}
		return result, nil
	default:
		return nil, newError(call, "não é possível chamar %s: só funções podem ser chamadas",
			describeValue(callee))
	}
}

// applyFunction executa o corpo da função em um ambiente novo, ligado ao
// ambiente onde a função foi criada (fn.Env), e não ao de quem chamou.
// Essa diferença é o escopo léxico:
//
//	var x = "global"
//	função mostre() { retorne x }
//	função teste() {
//	    var x = "local"
//	    retorne mostre()    // "global": mostre enxerga o x de onde foi escrita
//	}
func (ev *Evaluator) applyFunction(call *ast.CallExpression, fn *object.Function,
	args []object.Object) (object.Object, error) {
	if len(args) != len(fn.Parameters) {
		return nil, newError(call, "%s espera %s, mas recebeu %d",
			fn.Describe(), plural(len(fn.Parameters), "argumento", "argumentos"), len(args))
	}

	if ev.depth >= MaxCallDepth {
		return nil, newError(call, "limite de %d chamadas aninhadas atingido. "+
			"Uma recursão sem condição de parada pode causar isso", MaxCallDepth)
	}
	if err := ev.step(call); err != nil {
		return nil, err
	}
	ev.depth++
	defer func() { ev.depth-- }()

	callEnv := object.NewEnclosed(fn.Env)
	for i, param := range fn.Parameters {
		callEnv.Define(param.Name, args[i])
	}

	// O corpo roda direto no ambiente da chamada, sem um ambiente extra para
	// o bloco: parâmetros e variáveis do corpo ficam no mesmo escopo
	f, value, err := ev.execBlock(fn.Body, callEnv)
	if err != nil {
		// Na volta do erro, cada chamada acrescenta a si mesma ao rastro.
		// Só custa algo quando há erro: o caminho normal não guarda nada
		if re, ok := err.(*RuntimeError); ok {
			re.addFrame(Frame{Function: fn.FrameName(), Pos: call.Pos()})
		}
		return nil, err
	}
	if f == flowReturn {
		return value, nil
	}
	// Sem retorne, a função devolve nulo. pare e continue não chegam aqui:
	// o parser os recusa fora de laços.
	return object.NULL, nil
}

func plural(n int, singular, pluralForm string) string {
	word := pluralForm
	if n == 1 {
		word = singular
	}
	return strconv.Itoa(n) + " " + word
}
