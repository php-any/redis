package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type PipelinerExecMethod struct {
	source v9src.Pipeliner
}

func (h *PipelinerExecMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0, ret1 := h.source.Exec(ctx.GoContext())
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *PipelinerExecMethod) GetName() string            { return "exec" }
func (h *PipelinerExecMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *PipelinerExecMethod) GetIsStatic() bool          { return true }
func (h *PipelinerExecMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *PipelinerExecMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *PipelinerExecMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
