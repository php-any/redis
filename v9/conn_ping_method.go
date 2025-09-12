package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ConnPingMethod struct {
	source *v9src.Conn
}

func (h *ConnPingMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.Ping(ctx.GoContext())
	return data.NewClassValue(NewStatusCmdClassFrom(ret0), ctx), nil
}

func (h *ConnPingMethod) GetName() string            { return "ping" }
func (h *ConnPingMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ConnPingMethod) GetIsStatic() bool          { return true }
func (h *ConnPingMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ConnPingMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ConnPingMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
