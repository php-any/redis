package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ConnFlushDBAsyncMethod struct {
	source *v9src.Conn
}

func (h *ConnFlushDBAsyncMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.FlushDBAsync(ctx.GoContext())
	return data.NewClassValue(NewStatusCmdClassFrom(ret0), ctx), nil
}

func (h *ConnFlushDBAsyncMethod) GetName() string            { return "flushDBAsync" }
func (h *ConnFlushDBAsyncMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ConnFlushDBAsyncMethod) GetIsStatic() bool          { return true }
func (h *ConnFlushDBAsyncMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ConnFlushDBAsyncMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ConnFlushDBAsyncMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
