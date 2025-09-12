package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type PipelinerFlushDBAsyncMethod struct {
	source v9src.Pipeliner
}

func (h *PipelinerFlushDBAsyncMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.FlushDBAsync(ctx.GoContext())
	return data.NewClassValue(NewStatusCmdClassFrom(ret0), ctx), nil
}

func (h *PipelinerFlushDBAsyncMethod) GetName() string            { return "flushDBAsync" }
func (h *PipelinerFlushDBAsyncMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *PipelinerFlushDBAsyncMethod) GetIsStatic() bool          { return true }
func (h *PipelinerFlushDBAsyncMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *PipelinerFlushDBAsyncMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *PipelinerFlushDBAsyncMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
