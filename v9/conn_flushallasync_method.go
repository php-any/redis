package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ConnFlushAllAsyncMethod struct {
	source *v9src.Conn
}

func (h *ConnFlushAllAsyncMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.FlushAllAsync(ctx.GoContext())
	return data.NewClassValue(NewStatusCmdClassFrom(ret0), ctx), nil
}

func (h *ConnFlushAllAsyncMethod) GetName() string            { return "flushAllAsync" }
func (h *ConnFlushAllAsyncMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ConnFlushAllAsyncMethod) GetIsStatic() bool          { return true }
func (h *ConnFlushAllAsyncMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ConnFlushAllAsyncMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ConnFlushAllAsyncMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
