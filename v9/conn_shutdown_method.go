package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ConnShutdownMethod struct {
	source *v9src.Conn
}

func (h *ConnShutdownMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.Shutdown(ctx.GoContext())
	return data.NewClassValue(NewStatusCmdClassFrom(ret0), ctx), nil
}

func (h *ConnShutdownMethod) GetName() string            { return "shutdown" }
func (h *ConnShutdownMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ConnShutdownMethod) GetIsStatic() bool          { return true }
func (h *ConnShutdownMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ConnShutdownMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ConnShutdownMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
