package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ConnClientIDMethod struct {
	source *v9src.Conn
}

func (h *ConnClientIDMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.ClientID(ctx.GoContext())
	return data.NewClassValue(NewIntCmdClassFrom(ret0), ctx), nil
}

func (h *ConnClientIDMethod) GetName() string            { return "clientID" }
func (h *ConnClientIDMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ConnClientIDMethod) GetIsStatic() bool          { return true }
func (h *ConnClientIDMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ConnClientIDMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ConnClientIDMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
