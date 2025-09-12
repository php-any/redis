package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ClientFlushDBAsyncMethod struct {
	source *v9src.Client
}

func (h *ClientFlushDBAsyncMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.FlushDBAsync(ctx.GoContext())
	return data.NewClassValue(NewStatusCmdClassFrom(ret0), ctx), nil
}

func (h *ClientFlushDBAsyncMethod) GetName() string            { return "flushDBAsync" }
func (h *ClientFlushDBAsyncMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ClientFlushDBAsyncMethod) GetIsStatic() bool          { return true }
func (h *ClientFlushDBAsyncMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ClientFlushDBAsyncMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ClientFlushDBAsyncMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
