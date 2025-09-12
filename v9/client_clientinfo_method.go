package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ClientClientInfoMethod struct {
	source *v9src.Client
}

func (h *ClientClientInfoMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.ClientInfo(ctx.GoContext())
	return data.NewClassValue(NewClientInfoCmdClassFrom(ret0), ctx), nil
}

func (h *ClientClientInfoMethod) GetName() string            { return "clientInfo" }
func (h *ClientClientInfoMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ClientClientInfoMethod) GetIsStatic() bool          { return true }
func (h *ClientClientInfoMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ClientClientInfoMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ClientClientInfoMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
