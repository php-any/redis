package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ClientBgSaveMethod struct {
	source *v9src.Client
}

func (h *ClientBgSaveMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.BgSave(ctx.GoContext())
	return data.NewClassValue(NewStatusCmdClassFrom(ret0), ctx), nil
}

func (h *ClientBgSaveMethod) GetName() string            { return "bgSave" }
func (h *ClientBgSaveMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ClientBgSaveMethod) GetIsStatic() bool          { return true }
func (h *ClientBgSaveMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ClientBgSaveMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ClientBgSaveMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
