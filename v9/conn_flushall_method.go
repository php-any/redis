package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ConnFlushAllMethod struct {
	source *v9src.Conn
}

func (h *ConnFlushAllMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.FlushAll(ctx.GoContext())
	return data.NewClassValue(NewStatusCmdClassFrom(ret0), ctx), nil
}

func (h *ConnFlushAllMethod) GetName() string            { return "flushAll" }
func (h *ConnFlushAllMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ConnFlushAllMethod) GetIsStatic() bool          { return true }
func (h *ConnFlushAllMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ConnFlushAllMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ConnFlushAllMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
