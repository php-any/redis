package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type PipelinerFunctionStatsMethod struct {
	source v9src.Pipeliner
}

func (h *PipelinerFunctionStatsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.FunctionStats(ctx.GoContext())
	return data.NewClassValue(NewFunctionStatsCmdClassFrom(ret0), ctx), nil
}

func (h *PipelinerFunctionStatsMethod) GetName() string            { return "functionStats" }
func (h *PipelinerFunctionStatsMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *PipelinerFunctionStatsMethod) GetIsStatic() bool          { return true }
func (h *PipelinerFunctionStatsMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *PipelinerFunctionStatsMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *PipelinerFunctionStatsMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
