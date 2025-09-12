package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type PipelinerLastSaveMethod struct {
	source v9src.Pipeliner
}

func (h *PipelinerLastSaveMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.LastSave(ctx.GoContext())
	return data.NewClassValue(NewIntCmdClassFrom(ret0), ctx), nil
}

func (h *PipelinerLastSaveMethod) GetName() string            { return "lastSave" }
func (h *PipelinerLastSaveMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *PipelinerLastSaveMethod) GetIsStatic() bool          { return true }
func (h *PipelinerLastSaveMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *PipelinerLastSaveMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *PipelinerLastSaveMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
