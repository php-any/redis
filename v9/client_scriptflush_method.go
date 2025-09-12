package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ClientScriptFlushMethod struct {
	source *v9src.Client
}

func (h *ClientScriptFlushMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.ScriptFlush(ctx.GoContext())
	return data.NewClassValue(NewStatusCmdClassFrom(ret0), ctx), nil
}

func (h *ClientScriptFlushMethod) GetName() string            { return "scriptFlush" }
func (h *ClientScriptFlushMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ClientScriptFlushMethod) GetIsStatic() bool          { return true }
func (h *ClientScriptFlushMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ClientScriptFlushMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ClientScriptFlushMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
