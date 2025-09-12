package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ClientFunctionStatsMethod struct {
	source *v9src.Client
}

func (h *ClientFunctionStatsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.FunctionStats(ctx.GoContext())
	return data.NewClassValue(NewFunctionStatsCmdClassFrom(ret0), ctx), nil
}

func (h *ClientFunctionStatsMethod) GetName() string            { return "functionStats" }
func (h *ClientFunctionStatsMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ClientFunctionStatsMethod) GetIsStatic() bool          { return true }
func (h *ClientFunctionStatsMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ClientFunctionStatsMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ClientFunctionStatsMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
