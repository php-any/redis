package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ClientLastSaveMethod struct {
	source *v9src.Client
}

func (h *ClientLastSaveMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.LastSave(ctx.GoContext())
	return data.NewClassValue(NewIntCmdClassFrom(ret0), ctx), nil
}

func (h *ClientLastSaveMethod) GetName() string            { return "lastSave" }
func (h *ClientLastSaveMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ClientLastSaveMethod) GetIsStatic() bool          { return true }
func (h *ClientLastSaveMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ClientLastSaveMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ClientLastSaveMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
