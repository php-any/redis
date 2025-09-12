package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ClientFunctionDumpMethod struct {
	source *v9src.Client
}

func (h *ClientFunctionDumpMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.FunctionDump(ctx.GoContext())
	return data.NewClassValue(NewStringCmdClassFrom(ret0), ctx), nil
}

func (h *ClientFunctionDumpMethod) GetName() string            { return "functionDump" }
func (h *ClientFunctionDumpMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ClientFunctionDumpMethod) GetIsStatic() bool          { return true }
func (h *ClientFunctionDumpMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ClientFunctionDumpMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ClientFunctionDumpMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
