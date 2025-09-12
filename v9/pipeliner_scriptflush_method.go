package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type PipelinerScriptFlushMethod struct {
	source v9src.Pipeliner
}

func (h *PipelinerScriptFlushMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.ScriptFlush(ctx.GoContext())
	return data.NewClassValue(NewStatusCmdClassFrom(ret0), ctx), nil
}

func (h *PipelinerScriptFlushMethod) GetName() string            { return "scriptFlush" }
func (h *PipelinerScriptFlushMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *PipelinerScriptFlushMethod) GetIsStatic() bool          { return true }
func (h *PipelinerScriptFlushMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *PipelinerScriptFlushMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *PipelinerScriptFlushMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
