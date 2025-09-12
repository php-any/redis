package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ConnFunctionDumpMethod struct {
	source *v9src.Conn
}

func (h *ConnFunctionDumpMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.FunctionDump(ctx.GoContext())
	return data.NewClassValue(NewStringCmdClassFrom(ret0), ctx), nil
}

func (h *ConnFunctionDumpMethod) GetName() string            { return "functionDump" }
func (h *ConnFunctionDumpMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ConnFunctionDumpMethod) GetIsStatic() bool          { return true }
func (h *ConnFunctionDumpMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ConnFunctionDumpMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ConnFunctionDumpMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
