package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ConnScriptFlushMethod struct {
	source *v9src.Conn
}

func (h *ConnScriptFlushMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.ScriptFlush(ctx.GoContext())
	return data.NewClassValue(NewStatusCmdClassFrom(ret0), ctx), nil
}

func (h *ConnScriptFlushMethod) GetName() string            { return "scriptFlush" }
func (h *ConnScriptFlushMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ConnScriptFlushMethod) GetIsStatic() bool          { return true }
func (h *ConnScriptFlushMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ConnScriptFlushMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ConnScriptFlushMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
