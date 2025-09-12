package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ClientShutdownSaveMethod struct {
	source *v9src.Client
}

func (h *ClientShutdownSaveMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.ShutdownSave(ctx.GoContext())
	return data.NewClassValue(NewStatusCmdClassFrom(ret0), ctx), nil
}

func (h *ClientShutdownSaveMethod) GetName() string            { return "shutdownSave" }
func (h *ClientShutdownSaveMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ClientShutdownSaveMethod) GetIsStatic() bool          { return true }
func (h *ClientShutdownSaveMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ClientShutdownSaveMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ClientShutdownSaveMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
