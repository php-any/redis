package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type PipelinerFT_ListMethod struct {
	source v9src.Pipeliner
}

func (h *PipelinerFT_ListMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.FT_List(ctx.GoContext())
	return data.NewClassValue(NewStringSliceCmdClassFrom(ret0), ctx), nil
}

func (h *PipelinerFT_ListMethod) GetName() string            { return "fT_List" }
func (h *PipelinerFT_ListMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *PipelinerFT_ListMethod) GetIsStatic() bool          { return true }
func (h *PipelinerFT_ListMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *PipelinerFT_ListMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *PipelinerFT_ListMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
