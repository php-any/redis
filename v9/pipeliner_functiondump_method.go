package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type PipelinerFunctionDumpMethod struct {
	source v9src.Pipeliner
}

func (h *PipelinerFunctionDumpMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.FunctionDump(ctx.GoContext())
	return data.NewClassValue(NewStringCmdClassFrom(ret0), ctx), nil
}

func (h *PipelinerFunctionDumpMethod) GetName() string            { return "functionDump" }
func (h *PipelinerFunctionDumpMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *PipelinerFunctionDumpMethod) GetIsStatic() bool          { return true }
func (h *PipelinerFunctionDumpMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *PipelinerFunctionDumpMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *PipelinerFunctionDumpMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
