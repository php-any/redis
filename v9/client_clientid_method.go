package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ClientClientIDMethod struct {
	source *v9src.Client
}

func (h *ClientClientIDMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.ClientID(ctx.GoContext())
	return data.NewClassValue(NewIntCmdClassFrom(ret0), ctx), nil
}

func (h *ClientClientIDMethod) GetName() string            { return "clientID" }
func (h *ClientClientIDMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ClientClientIDMethod) GetIsStatic() bool          { return true }
func (h *ClientClientIDMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ClientClientIDMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ClientClientIDMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
