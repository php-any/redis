package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type PipelinerSaveMethod struct {
	source v9src.Pipeliner
}

func (h *PipelinerSaveMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.Save(ctx.GoContext())
	return data.NewClassValue(NewStatusCmdClassFrom(ret0), ctx), nil
}

func (h *PipelinerSaveMethod) GetName() string            { return "save" }
func (h *PipelinerSaveMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *PipelinerSaveMethod) GetIsStatic() bool          { return true }
func (h *PipelinerSaveMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *PipelinerSaveMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *PipelinerSaveMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
