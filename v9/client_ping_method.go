package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ClientPingMethod struct {
	source *v9src.Client
}

func (h *ClientPingMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.Ping(ctx.GoContext())
	return data.NewClassValue(NewStatusCmdClassFrom(ret0), ctx), nil
}

func (h *ClientPingMethod) GetName() string            { return "ping" }
func (h *ClientPingMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ClientPingMethod) GetIsStatic() bool          { return true }
func (h *ClientPingMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ClientPingMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ClientPingMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
