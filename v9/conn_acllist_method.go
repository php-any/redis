package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ConnACLListMethod struct {
	source *v9src.Conn
}

func (h *ConnACLListMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.ACLList(ctx.GoContext())
	return data.NewClassValue(NewStringSliceCmdClassFrom(ret0), ctx), nil
}

func (h *ConnACLListMethod) GetName() string            { return "aCLList" }
func (h *ConnACLListMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ConnACLListMethod) GetIsStatic() bool          { return true }
func (h *ConnACLListMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ConnACLListMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ConnACLListMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
