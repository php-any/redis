package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ConnFunctionKillMethod struct {
	source *v9src.Conn
}

func (h *ConnFunctionKillMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.FunctionKill(ctx.GoContext())
	return data.NewClassValue(NewStringCmdClassFrom(ret0), ctx), nil
}

func (h *ConnFunctionKillMethod) GetName() string            { return "functionKill" }
func (h *ConnFunctionKillMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ConnFunctionKillMethod) GetIsStatic() bool          { return true }
func (h *ConnFunctionKillMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ConnFunctionKillMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ConnFunctionKillMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
