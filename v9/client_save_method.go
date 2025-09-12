package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ClientSaveMethod struct {
	source *v9src.Client
}

func (h *ClientSaveMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.Save(ctx.GoContext())
	return data.NewClassValue(NewStatusCmdClassFrom(ret0), ctx), nil
}

func (h *ClientSaveMethod) GetName() string            { return "save" }
func (h *ClientSaveMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ClientSaveMethod) GetIsStatic() bool          { return true }
func (h *ClientSaveMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ClientSaveMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ClientSaveMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
