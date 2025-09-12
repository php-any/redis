package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type PipelinerACLListMethod struct {
	source v9src.Pipeliner
}

func (h *PipelinerACLListMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.ACLList(ctx.GoContext())
	return data.NewClassValue(NewStringSliceCmdClassFrom(ret0), ctx), nil
}

func (h *PipelinerACLListMethod) GetName() string            { return "aCLList" }
func (h *PipelinerACLListMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *PipelinerACLListMethod) GetIsStatic() bool          { return true }
func (h *PipelinerACLListMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *PipelinerACLListMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *PipelinerACLListMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
