package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ConnFunctionFlushAsyncMethod struct {
	source *v9src.Conn
}

func (h *ConnFunctionFlushAsyncMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.FunctionFlushAsync(ctx.GoContext())
	return data.NewClassValue(NewStringCmdClassFrom(ret0), ctx), nil
}

func (h *ConnFunctionFlushAsyncMethod) GetName() string            { return "functionFlushAsync" }
func (h *ConnFunctionFlushAsyncMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ConnFunctionFlushAsyncMethod) GetIsStatic() bool          { return true }
func (h *ConnFunctionFlushAsyncMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ConnFunctionFlushAsyncMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ConnFunctionFlushAsyncMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
