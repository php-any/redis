package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type PipelinerFlushAllAsyncMethod struct {
	source v9src.Pipeliner
}

func (h *PipelinerFlushAllAsyncMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.FlushAllAsync(ctx.GoContext())
	return data.NewClassValue(NewStatusCmdClassFrom(ret0), ctx), nil
}

func (h *PipelinerFlushAllAsyncMethod) GetName() string            { return "flushAllAsync" }
func (h *PipelinerFlushAllAsyncMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *PipelinerFlushAllAsyncMethod) GetIsStatic() bool          { return true }
func (h *PipelinerFlushAllAsyncMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *PipelinerFlushAllAsyncMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *PipelinerFlushAllAsyncMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
