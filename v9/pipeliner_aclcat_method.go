package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type PipelinerACLCatMethod struct {
	source v9src.Pipeliner
}

func (h *PipelinerACLCatMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.ACLCat(ctx.GoContext())
	return data.NewClassValue(NewStringSliceCmdClassFrom(ret0), ctx), nil
}

func (h *PipelinerACLCatMethod) GetName() string            { return "aCLCat" }
func (h *PipelinerACLCatMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *PipelinerACLCatMethod) GetIsStatic() bool          { return true }
func (h *PipelinerACLCatMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *PipelinerACLCatMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *PipelinerACLCatMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
