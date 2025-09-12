package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ConnFlushDBMethod struct {
	source *v9src.Conn
}

func (h *ConnFlushDBMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.FlushDB(ctx.GoContext())
	return data.NewClassValue(NewStatusCmdClassFrom(ret0), ctx), nil
}

func (h *ConnFlushDBMethod) GetName() string            { return "flushDB" }
func (h *ConnFlushDBMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ConnFlushDBMethod) GetIsStatic() bool          { return true }
func (h *ConnFlushDBMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ConnFlushDBMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ConnFlushDBMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
