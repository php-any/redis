package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ClientACLListMethod struct {
	source *v9src.Client
}

func (h *ClientACLListMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.ACLList(ctx.GoContext())
	return data.NewClassValue(NewStringSliceCmdClassFrom(ret0), ctx), nil
}

func (h *ClientACLListMethod) GetName() string            { return "aCLList" }
func (h *ClientACLListMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ClientACLListMethod) GetIsStatic() bool          { return true }
func (h *ClientACLListMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ClientACLListMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ClientACLListMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
