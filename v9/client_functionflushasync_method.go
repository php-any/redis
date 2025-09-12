package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ClientFunctionFlushAsyncMethod struct {
	source *v9src.Client
}

func (h *ClientFunctionFlushAsyncMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.FunctionFlushAsync(ctx.GoContext())
	return data.NewClassValue(NewStringCmdClassFrom(ret0), ctx), nil
}

func (h *ClientFunctionFlushAsyncMethod) GetName() string            { return "functionFlushAsync" }
func (h *ClientFunctionFlushAsyncMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ClientFunctionFlushAsyncMethod) GetIsStatic() bool          { return true }
func (h *ClientFunctionFlushAsyncMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ClientFunctionFlushAsyncMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ClientFunctionFlushAsyncMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
