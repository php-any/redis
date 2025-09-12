package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type PipelinerBgSaveMethod struct {
	source v9src.Pipeliner
}

func (h *PipelinerBgSaveMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.BgSave(ctx.GoContext())
	return data.NewClassValue(NewStatusCmdClassFrom(ret0), ctx), nil
}

func (h *PipelinerBgSaveMethod) GetName() string            { return "bgSave" }
func (h *PipelinerBgSaveMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *PipelinerBgSaveMethod) GetIsStatic() bool          { return true }
func (h *PipelinerBgSaveMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *PipelinerBgSaveMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *PipelinerBgSaveMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
