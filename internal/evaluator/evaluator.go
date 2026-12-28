// Pacote evaluator executa a árvore sintática: é um interpretador
// tree-walking, que percorre a árvore e avalia cada nó recursivamente.
//
// Expressões produzem valores (evalExpression). Comandos produzem efeitos e
// um "fluxo" (execStatement): seguir para o próximo comando, sair do laço
// (pare), ir para a próxima volta (continue) ou sair da função (retorne).
package evaluator

import (
	"bufio"
	"fmt"
	"io"
	"math"
	"os"

	"github.com/DevMacielJr/caju/internal/ast"
	"github.com/DevMacielJr/caju/internal/object"
	"github.com/DevMacielJr/caju/internal/token"
)

// RuntimeError é um erro durante a execução, com a posição do trecho que o
// causou.
type RuntimeError struct {
	Pos token.Position
	Msg string
	// Trace guarda as chamadas de função em andamento quando o erro
	// aconteceu, da mais recente para a mais antiga. Fica vazio para um
	// erro fora de funções.
	Trace []Frame
}

func (e *RuntimeError) Error() string {
	return fmt.Sprintf("%v: %s", e.Pos, e.Msg)
}

func (e *RuntimeError) addFrame(f Frame) {
	e.Trace = append(e.Trace, f)
}

// Frame é uma chamada de função no rastro de um erro: qual função foi
// chamada e onde estava a chamada.
type Frame struct {
	Function string // o nome, ou "função anônima"
	Pos      token.Position
}

func newError(node ast.Node, format string, args ...any) *RuntimeError {
	return &RuntimeError{Pos: node.Pos(), Msg: fmt.Sprintf(format, args...)}
}

// flow diz como um comando terminou. pare, continue e retorne interrompem
// os comandos seguintes e "sobem" pela árvore até o laço ou a função que os
// trata.
type flow int

const (
	flowNormal   flow = iota // segue para o próximo comando
	flowBreak                // pare
	flowContinue             // continue
	flowReturn               // retorne, com o valor ao lado
)

// Evaluator executa programas. Guarda a profundidade das chamadas em
// andamento, então um mesmo Evaluator não deve executar dois programas ao
// mesmo tempo (em goroutines diferentes).
type Evaluator struct {
	depth int
	// out e in são usados por escreva() e leia()
	out io.Writer
	in  *bufio.Reader
	// builtins são as funções nativas. Elas ficam "fora" do ambiente
	// global: um programa pode declarar var tamanho = 3, e esse nome passa
	// a esconder a função nativa, como acontece com variáveis de blocos.
	builtins map[string]*object.Builtin

	limits Limits
	// steps conta os passos da execução atual (veja Limits.MaxSteps)
	steps int
}

// New cria um avaliador que escreve na saída padrão e lê da entrada padrão.
func New() *Evaluator {
	ev := &Evaluator{out: os.Stdout, in: bufio.NewReader(os.Stdin), limits: DefaultLimits}
	ev.builtins = ev.newBuiltins()
	return ev
}

// SetOutput muda para onde escreva() escreve, como um buffer nos testes ou
// a página do playground.
func (ev *Evaluator) SetOutput(w io.Writer) {
	ev.out = w
}

// SetInput muda de onde leia() lê.
//
// Se r já for um *bufio.Reader, ele é usado direto. O REPL precisa disso:
// ele lê as linhas digitadas do mesmo terminal que leia(), e dois buffers
// separados disputariam os mesmos caracteres.
func (ev *Evaluator) SetInput(r io.Reader) {
	if br, ok := r.(*bufio.Reader); ok {
		ev.in = br
		return
	}
	ev.in = bufio.NewReader(r)
}

// Eval executa o programa no ambiente dado. Devolve o valor do último
// comando, se ele for uma expressão, ou nulo. O REPL usa esse valor para
// mostrar o resultado de "1 + 2" sem precisar de escreva().
func (ev *Evaluator) Eval(program *ast.Program, env *object.Environment) (object.Object, error) {
	var result object.Object = object.NULL
	// O limite de passos vale para cada execução: no REPL, para cada entrada
	ev.steps = 0
	for _, stmt := range program.Statements {
		if es, ok := stmt.(*ast.ExpressionStatement); ok {
			value, err := ev.evalExpression(es.Expression, env)
			if err != nil {
				return nil, err
			}
			result = value
			continue
		}
		// No nível do programa, o parser já recusa pare, continue e retorne,
		// então o fluxo é sempre normal
		if _, _, err := ev.execStatement(stmt, env); err != nil {
			return nil, err
		}
		result = object.NULL
	}
	return result, nil
}

func (ev *Evaluator) execStatement(stmt ast.Statement, env *object.Environment) (flow, object.Object, error) {
	switch s := stmt.(type) {
	case *ast.ExpressionStatement:
		_, err := ev.evalExpression(s.Expression, env)
		return flowNormal, nil, err

	case *ast.VarStatement:
		value, err := ev.evalExpression(s.Value, env)
		if err != nil {
			return flowNormal, nil, err
		}
		// Em var dobro = função(x) { ... }, a função anônima ganha o nome da
		// variável, para as mensagens de erro dizerem "a função dobro"
		if fn, ok := value.(*object.Function); ok && fn.Name == "" {
			if _, isLiteral := s.Value.(*ast.FunctionLiteral); isLiteral {
				fn.Name = s.Name.Name
			}
		}
		if !env.Define(s.Name.Name, value) {
			return flowNormal, nil, newError(s.Name,
				"a variável '%s' já foi declarada neste bloco. Para mudar o valor, use %s = ...",
				s.Name.Name, s.Name.Name)
		}
		return flowNormal, nil, nil

	case *ast.AssignStatement:
		return flowNormal, nil, ev.execAssign(s, env)

	case *ast.BlockStatement:
		return ev.execBlock(s, object.NewEnclosed(env))

	case *ast.IfStatement:
		return ev.execIf(s, env)

	case *ast.WhileStatement:
		return ev.execWhile(s, env)

	case *ast.BreakStatement:
		return flowBreak, nil, nil

	case *ast.ContinueStatement:
		return flowContinue, nil, nil

	case *ast.ReturnStatement:
		if s.Value == nil {
			return flowReturn, object.NULL, nil
		}
		value, err := ev.evalExpression(s.Value, env)
		if err != nil {
			return flowNormal, nil, err
		}
		return flowReturn, value, nil

	case *ast.ForStatement:
		return ev.execFor(s, env)

	case *ast.FunctionStatement:
		return flowNormal, nil, ev.execFunctionStatement(s, env)

	default:
		return flowNormal, nil, newError(stmt, "comando desconhecido: %T", stmt)
	}
}

// execBlock executa os comandos de um bloco no ambiente dado, que o chamador
// cria. Para no primeiro comando que não termina com fluxo normal.
func (ev *Evaluator) execBlock(block *ast.BlockStatement, env *object.Environment) (flow, object.Object, error) {
	for _, stmt := range block.Statements {
		f, value, err := ev.execStatement(stmt, env)
		if err != nil || f != flowNormal {
			return f, value, err
		}
	}
	return flowNormal, nil, nil
}

func (ev *Evaluator) execAssign(s *ast.AssignStatement, env *object.Environment) error {
	switch target := s.Target.(type) {
	case *ast.Identifier:
		value, err := ev.evalExpression(s.Value, env)
		if err != nil {
			return err
		}
		if !env.Assign(target.Name, value) {
			return newError(target, "a variável '%s' não foi declarada. Para criá-la, use var %s = ...",
				target.Name, target.Name)
		}
		return nil
	case *ast.IndexExpression:
		return ev.execIndexAssign(target, s.Value, env)
	default:
		// O parser só aceita nomes e índices do lado esquerdo do '='
		return newError(s, "não é possível atribuir a %s", s.Target)
	}
}

func (ev *Evaluator) execIf(s *ast.IfStatement, env *object.Environment) (flow, object.Object, error) {
	ok, err := ev.evalCondition(s.Condition, "se", env)
	if err != nil {
		return flowNormal, nil, err
	}
	if ok {
		return ev.execBlock(s.Consequence, object.NewEnclosed(env))
	}
	switch alt := s.Alternative.(type) {
	case nil:
		return flowNormal, nil, nil
	case *ast.BlockStatement:
		return ev.execBlock(alt, object.NewEnclosed(env))
	default:
		// senão se ...: outro IfStatement
		return ev.execStatement(alt, env)
	}
}

func (ev *Evaluator) execWhile(s *ast.WhileStatement, env *object.Environment) (flow, object.Object, error) {
	for {
		if err := ev.step(s); err != nil {
			return flowNormal, nil, err
		}
		ok, err := ev.evalCondition(s.Condition, "enquanto", env)
		if err != nil || !ok {
			return flowNormal, nil, err
		}
		// Cada volta tem um ambiente novo: uma variável declarada no corpo
		// não sobra para a volta seguinte
		f, value, err := ev.execBlock(s.Body, object.NewEnclosed(env))
		if err != nil {
			return flowNormal, nil, err
		}
		switch f {
		case flowBreak:
			return flowNormal, nil, nil
		case flowReturn:
			return f, value, nil
		case flowNormal, flowContinue:
			// segue para a próxima volta
		}
	}
}

// evalCondition avalia a condição de se ou enquanto, que precisa ser um
// valor lógico. O Caju não converte números ou textos em lógicos: "se 0"
// é um erro, e não um "falso" silencioso.
func (ev *Evaluator) evalCondition(cond ast.Expression, keyword string, env *object.Environment) (bool, error) {
	value, err := ev.evalExpression(cond, env)
	if err != nil {
		return false, err
	}
	b, ok := value.(*object.Boolean)
	if !ok {
		return false, newError(cond,
			"a condição do '%s' deve ser um valor lógico (verdadeiro ou falso), mas é %s. "+
				"Use uma comparação, como x != 0", keyword, describeValue(value))
	}
	return b.Value, nil
}

func (ev *Evaluator) evalExpression(expr ast.Expression, env *object.Environment) (object.Object, error) {
	switch e := expr.(type) {
	case *ast.IntegerLiteral:
		return &object.Integer{Value: e.Value}, nil
	case *ast.FloatLiteral:
		return &object.Float{Value: e.Value}, nil
	case *ast.StringLiteral:
		return &object.String{Value: e.Value}, nil
	case *ast.BooleanLiteral:
		return object.NativeBool(e.Value), nil
	case *ast.NullLiteral:
		return object.NULL, nil

	case *ast.Identifier:
		if value, ok := env.Get(e.Name); ok {
			return value, nil
		}
		if builtin, ok := ev.builtins[e.Name]; ok {
			return builtin, nil
		}
		return nil, newError(e, "a variável '%s' não foi declarada", e.Name)

	case *ast.PrefixExpression:
		right, err := ev.evalExpression(e.Right, env)
		if err != nil {
			return nil, err
		}
		return evalPrefix(e, right)

	case *ast.InfixExpression:
		if e.Operator == token.And || e.Operator == token.Or {
			return ev.evalLogical(e, env)
		}
		left, err := ev.evalExpression(e.Left, env)
		if err != nil {
			return nil, err
		}
		right, err := ev.evalExpression(e.Right, env)
		if err != nil {
			return nil, err
		}
		if err := ev.checkConcat(e, left, right); err != nil {
			return nil, err
		}
		return evalInfix(e, left, right)

	case *ast.FunctionLiteral:
		return newFunction(e, env), nil
	case *ast.CallExpression:
		return ev.evalCall(e, env)
	case *ast.ListLiteral:
		return ev.evalList(e, env)
	case *ast.DictLiteral:
		return ev.evalDict(e, env)
	case *ast.IndexExpression:
		return ev.evalIndex(e, env)

	default:
		return nil, newError(expr, "expressão desconhecida: %T", expr)
	}
}

func evalPrefix(e *ast.PrefixExpression, right object.Object) (object.Object, error) {
	switch e.Operator {
	case token.Minus:
		switch r := right.(type) {
		case *object.Integer:
			// -(-9223372036854775808) não cabe em 64 bits
			if r.Value == math.MinInt64 {
				return nil, newError(e, "%s", errIntOverflow)
			}
			return &object.Integer{Value: -r.Value}, nil
		case *object.Float:
			return &object.Float{Value: -r.Value}, nil
		default:
			return nil, newError(e, "o '-' só se aplica a números, mas o valor é %s", describeValue(right))
		}
	case token.Not:
		b, ok := right.(*object.Boolean)
		if !ok {
			return nil, newError(e, "'não' espera um valor lógico, mas o valor é %s", describeValue(right))
		}
		return object.NativeBool(!b.Value), nil
	default:
		return nil, newError(e, "operador prefixo desconhecido: %s", ast.OperatorText(e.Operator))
	}
}

// evalLogical avalia 'e' e 'ou' com curto-circuito: em "falso e x", o x nem
// é avaliado, porque o resultado já é falso. Isso permite escrever
// "i < tamanho(lista) e lista[i] > 0" sem acessar um índice inválido.
func (ev *Evaluator) evalLogical(e *ast.InfixExpression, env *object.Environment) (object.Object, error) {
	left, err := ev.evalLogicalOperand(e, e.Left, "esquerdo", env)
	if err != nil {
		return nil, err
	}
	if e.Operator == token.And && !left {
		return object.False, nil
	}
	if e.Operator == token.Or && left {
		return object.True, nil
	}
	right, err := ev.evalLogicalOperand(e, e.Right, "direito", env)
	if err != nil {
		return nil, err
	}
	return object.NativeBool(right), nil
}

func (ev *Evaluator) evalLogicalOperand(e *ast.InfixExpression, operand ast.Expression,
	side string, env *object.Environment) (bool, error) {
	value, err := ev.evalExpression(operand, env)
	if err != nil {
		return false, err
	}
	b, ok := value.(*object.Boolean)
	if !ok {
		return false, newError(e, "'%s' espera valores lógicos, mas o lado %s é %s",
			ast.OperatorText(e.Operator), side, describeValue(value))
	}
	return b.Value, nil
}

// describeValue descreve um valor nas mensagens de erro: o tipo e, se for
// curto, o próprio valor, como em "inteiro (5)".
func describeValue(obj object.Object) string {
	if obj == object.NULL {
		return "nulo"
	}
	repr := object.Repr(obj)
	if len([]rune(repr)) > 20 {
		return string(obj.Type())
	}
	return fmt.Sprintf("%s (%s)", obj.Type(), repr)
}
