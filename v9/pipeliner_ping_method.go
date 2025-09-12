package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type PipelinerPingMethod struct {
	source v9src.Pipeliner
}

func (h *PipelinerPingMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.Ping(ctx.GoContext())
	return data.NewClassValue(NewStatusCmdClassFrom(ret0), ctx), nil
}

func (h *PipelinerPingMethod) GetName() string            { return "ping" }
func (h *PipelinerPingMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *PipelinerPingMethod) GetIsStatic() bool          { return true }
func (h *PipelinerPingMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *PipelinerPingMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *PipelinerPingMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
