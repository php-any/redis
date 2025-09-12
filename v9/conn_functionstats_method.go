package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ConnFunctionStatsMethod struct {
	source *v9src.Conn
}

func (h *ConnFunctionStatsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.FunctionStats(ctx.GoContext())
	return data.NewClassValue(NewFunctionStatsCmdClassFrom(ret0), ctx), nil
}

func (h *ConnFunctionStatsMethod) GetName() string            { return "functionStats" }
func (h *ConnFunctionStatsMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ConnFunctionStatsMethod) GetIsStatic() bool          { return true }
func (h *ConnFunctionStatsMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ConnFunctionStatsMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ConnFunctionStatsMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
