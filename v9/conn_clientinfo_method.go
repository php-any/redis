package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ConnClientInfoMethod struct {
	source *v9src.Conn
}

func (h *ConnClientInfoMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.ClientInfo(ctx.GoContext())
	return data.NewClassValue(NewClientInfoCmdClassFrom(ret0), ctx), nil
}

func (h *ConnClientInfoMethod) GetName() string            { return "clientInfo" }
func (h *ConnClientInfoMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ConnClientInfoMethod) GetIsStatic() bool          { return true }
func (h *ConnClientInfoMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ConnClientInfoMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ConnClientInfoMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
