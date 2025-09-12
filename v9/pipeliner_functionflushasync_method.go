package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type PipelinerFunctionFlushAsyncMethod struct {
	source v9src.Pipeliner
}

func (h *PipelinerFunctionFlushAsyncMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.FunctionFlushAsync(ctx.GoContext())
	return data.NewClassValue(NewStringCmdClassFrom(ret0), ctx), nil
}

func (h *PipelinerFunctionFlushAsyncMethod) GetName() string            { return "functionFlushAsync" }
func (h *PipelinerFunctionFlushAsyncMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *PipelinerFunctionFlushAsyncMethod) GetIsStatic() bool          { return true }
func (h *PipelinerFunctionFlushAsyncMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *PipelinerFunctionFlushAsyncMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *PipelinerFunctionFlushAsyncMethod) GetReturnType() data.Types {
	return data.NewBaseType("void")
}
