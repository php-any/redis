package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type PipelinerFunctionFlushMethod struct {
	source v9src.Pipeliner
}

func (h *PipelinerFunctionFlushMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.FunctionFlush(ctx.GoContext())
	return data.NewClassValue(NewStringCmdClassFrom(ret0), ctx), nil
}

func (h *PipelinerFunctionFlushMethod) GetName() string            { return "functionFlush" }
func (h *PipelinerFunctionFlushMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *PipelinerFunctionFlushMethod) GetIsStatic() bool          { return true }
func (h *PipelinerFunctionFlushMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *PipelinerFunctionFlushMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *PipelinerFunctionFlushMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
