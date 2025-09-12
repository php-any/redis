package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ClientACLCatMethod struct {
	source *v9src.Client
}

func (h *ClientACLCatMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.ACLCat(ctx.GoContext())
	return data.NewClassValue(NewStringSliceCmdClassFrom(ret0), ctx), nil
}

func (h *ClientACLCatMethod) GetName() string            { return "aCLCat" }
func (h *ClientACLCatMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ClientACLCatMethod) GetIsStatic() bool          { return true }
func (h *ClientACLCatMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ClientACLCatMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ClientACLCatMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
