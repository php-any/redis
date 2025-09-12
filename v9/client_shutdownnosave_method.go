package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ClientShutdownNoSaveMethod struct {
	source *v9src.Client
}

func (h *ClientShutdownNoSaveMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.ShutdownNoSave(ctx.GoContext())
	return data.NewClassValue(NewStatusCmdClassFrom(ret0), ctx), nil
}

func (h *ClientShutdownNoSaveMethod) GetName() string            { return "shutdownNoSave" }
func (h *ClientShutdownNoSaveMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ClientShutdownNoSaveMethod) GetIsStatic() bool          { return true }
func (h *ClientShutdownNoSaveMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ClientShutdownNoSaveMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ClientShutdownNoSaveMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
