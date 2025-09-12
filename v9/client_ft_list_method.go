package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ClientFT_ListMethod struct {
	source *v9src.Client
}

func (h *ClientFT_ListMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.FT_List(ctx.GoContext())
	return data.NewClassValue(NewStringSliceCmdClassFrom(ret0), ctx), nil
}

func (h *ClientFT_ListMethod) GetName() string            { return "fT_List" }
func (h *ClientFT_ListMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ClientFT_ListMethod) GetIsStatic() bool          { return true }
func (h *ClientFT_ListMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ClientFT_ListMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ClientFT_ListMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
