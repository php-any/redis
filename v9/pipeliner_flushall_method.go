package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type PipelinerFlushAllMethod struct {
	source v9src.Pipeliner
}

func (h *PipelinerFlushAllMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.FlushAll(ctx.GoContext())
	return data.NewClassValue(NewStatusCmdClassFrom(ret0), ctx), nil
}

func (h *PipelinerFlushAllMethod) GetName() string            { return "flushAll" }
func (h *PipelinerFlushAllMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *PipelinerFlushAllMethod) GetIsStatic() bool          { return true }
func (h *PipelinerFlushAllMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *PipelinerFlushAllMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *PipelinerFlushAllMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
