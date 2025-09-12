package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ClientFlushAllAsyncMethod struct {
	source *v9src.Client
}

func (h *ClientFlushAllAsyncMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.FlushAllAsync(ctx.GoContext())
	return data.NewClassValue(NewStatusCmdClassFrom(ret0), ctx), nil
}

func (h *ClientFlushAllAsyncMethod) GetName() string            { return "flushAllAsync" }
func (h *ClientFlushAllAsyncMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ClientFlushAllAsyncMethod) GetIsStatic() bool          { return true }
func (h *ClientFlushAllAsyncMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ClientFlushAllAsyncMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ClientFlushAllAsyncMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
