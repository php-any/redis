package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ConnACLCatMethod struct {
	source *v9src.Conn
}

func (h *ConnACLCatMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.ACLCat(ctx.GoContext())
	return data.NewClassValue(NewStringSliceCmdClassFrom(ret0), ctx), nil
}

func (h *ConnACLCatMethod) GetName() string            { return "aCLCat" }
func (h *ConnACLCatMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ConnACLCatMethod) GetIsStatic() bool          { return true }
func (h *ConnACLCatMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ConnACLCatMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ConnACLCatMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
