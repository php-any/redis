package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ClientFunctionKillMethod struct {
	source *v9src.Client
}

func (h *ClientFunctionKillMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.FunctionKill(ctx.GoContext())
	return data.NewClassValue(NewStringCmdClassFrom(ret0), ctx), nil
}

func (h *ClientFunctionKillMethod) GetName() string            { return "functionKill" }
func (h *ClientFunctionKillMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ClientFunctionKillMethod) GetIsStatic() bool          { return true }
func (h *ClientFunctionKillMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ClientFunctionKillMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ClientFunctionKillMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
