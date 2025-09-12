package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type PipelinerFunctionKillMethod struct {
	source v9src.Pipeliner
}

func (h *PipelinerFunctionKillMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.FunctionKill(ctx.GoContext())
	return data.NewClassValue(NewStringCmdClassFrom(ret0), ctx), nil
}

func (h *PipelinerFunctionKillMethod) GetName() string            { return "functionKill" }
func (h *PipelinerFunctionKillMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *PipelinerFunctionKillMethod) GetIsStatic() bool          { return true }
func (h *PipelinerFunctionKillMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *PipelinerFunctionKillMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *PipelinerFunctionKillMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
