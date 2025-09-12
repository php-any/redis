package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ClientShutdownMethod struct {
	source *v9src.Client
}

func (h *ClientShutdownMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.Shutdown(ctx.GoContext())
	return data.NewClassValue(NewStatusCmdClassFrom(ret0), ctx), nil
}

func (h *ClientShutdownMethod) GetName() string            { return "shutdown" }
func (h *ClientShutdownMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ClientShutdownMethod) GetIsStatic() bool          { return true }
func (h *ClientShutdownMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ClientShutdownMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ClientShutdownMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
