package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type PipelinerReadOnlyMethod struct {
	source v9src.Pipeliner
}

func (h *PipelinerReadOnlyMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.ReadOnly(ctx.GoContext())
	return data.NewClassValue(NewStatusCmdClassFrom(ret0), ctx), nil
}

func (h *PipelinerReadOnlyMethod) GetName() string            { return "readOnly" }
func (h *PipelinerReadOnlyMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *PipelinerReadOnlyMethod) GetIsStatic() bool          { return true }
func (h *PipelinerReadOnlyMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *PipelinerReadOnlyMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *PipelinerReadOnlyMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
