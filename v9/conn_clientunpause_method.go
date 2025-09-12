package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ConnClientUnpauseMethod struct {
	source *v9src.Conn
}

func (h *ConnClientUnpauseMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.ClientUnpause(ctx.GoContext())
	return data.NewClassValue(NewBoolCmdClassFrom(ret0), ctx), nil
}

func (h *ConnClientUnpauseMethod) GetName() string            { return "clientUnpause" }
func (h *ConnClientUnpauseMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ConnClientUnpauseMethod) GetIsStatic() bool          { return true }
func (h *ConnClientUnpauseMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ConnClientUnpauseMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ConnClientUnpauseMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
