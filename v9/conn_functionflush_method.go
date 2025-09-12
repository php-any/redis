package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ConnFunctionFlushMethod struct {
	source *v9src.Conn
}

func (h *ConnFunctionFlushMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.FunctionFlush(ctx.GoContext())
	return data.NewClassValue(NewStringCmdClassFrom(ret0), ctx), nil
}

func (h *ConnFunctionFlushMethod) GetName() string            { return "functionFlush" }
func (h *ConnFunctionFlushMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ConnFunctionFlushMethod) GetIsStatic() bool          { return true }
func (h *ConnFunctionFlushMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ConnFunctionFlushMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ConnFunctionFlushMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
