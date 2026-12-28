package evaluator

import (
	"github.com/DevMacielJr/caju/internal/ast"
	"github.com/DevMacielJr/caju/internal/object"
)

// Limits protege o interpretador de programas que nunca terminam ou que
// crescem sem parar. Sem eles, um "s = s + s" num laço esgotaria a memória
// e derrubaria o processo inteiro, sem mensagem nenhuma.
type Limits struct {
	// MaxSteps limita os passos de uma execução: cada volta de laço e cada
	// chamada de função conta um. Zero quer dizer sem limite, o padrão: um
	// programa pode rodar o tempo que precisar, e Ctrl+C o interrompe. Os
	// testes de fuzzing usam um limite pequeno, porque o fuzzer encontra
	// laços infinitos em segundos.
	MaxSteps int
	// MaxTextSize limita o tamanho de um texto, em bytes.
	MaxTextSize int
	// MaxRangeSize limita intervalo(), que cria a lista inteira na memória.
	MaxRangeSize int
}

// DefaultLimits são os limites de um Evaluator novo.
var DefaultLimits = Limits{
	MaxSteps:     0,
	MaxTextSize:  100_000_000,
	MaxRangeSize: 10_000_000,
}

// SetLimits troca os limites. Valores zero em MaxTextSize e MaxRangeSize
// também querem dizer sem limite.
func (ev *Evaluator) SetLimits(l Limits) {
	ev.limits = l
}

// step conta um passo e confere o limite.
func (ev *Evaluator) step(node ast.Node) error {
	ev.steps++
	if ev.limits.MaxSteps > 0 && ev.steps > ev.limits.MaxSteps {
		return newError(node, "o programa passou do limite de %d passos "+
			"(voltas de laço e chamadas de função)", ev.limits.MaxSteps)
	}
	return nil
}

// checkConcat confere, antes de juntar dois textos, se o resultado cabe no
// limite. Conferir antes evita criar o texto gigante só para recusá-lo.
func (ev *Evaluator) checkConcat(e *ast.InfixExpression, left, right object.Object) error {
	a, ok1 := left.(*object.String)
	b, ok2 := right.(*object.String)
	if !ok1 || !ok2 || ev.limits.MaxTextSize <= 0 {
		return nil
	}
	if len(a.Value)+len(b.Value) > ev.limits.MaxTextSize {
		return newError(e, "o texto ficaria grande demais: o limite é de %d bytes", ev.limits.MaxTextSize)
	}
	return nil
}
