package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ClientFunctionFlushMethod struct {
	source *v9src.Client
}

func (h *ClientFunctionFlushMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.FunctionFlush(ctx.GoContext())
	return data.NewClassValue(NewStringCmdClassFrom(ret0), ctx), nil
}

func (h *ClientFunctionFlushMethod) GetName() string            { return "functionFlush" }
func (h *ClientFunctionFlushMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ClientFunctionFlushMethod) GetIsStatic() bool          { return true }
func (h *ClientFunctionFlushMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ClientFunctionFlushMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ClientFunctionFlushMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
