package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ConnShutdownSaveMethod struct {
	source *v9src.Conn
}

func (h *ConnShutdownSaveMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.ShutdownSave(ctx.GoContext())
	return data.NewClassValue(NewStatusCmdClassFrom(ret0), ctx), nil
}

func (h *ConnShutdownSaveMethod) GetName() string            { return "shutdownSave" }
func (h *ConnShutdownSaveMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ConnShutdownSaveMethod) GetIsStatic() bool          { return true }
func (h *ConnShutdownSaveMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ConnShutdownSaveMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ConnShutdownSaveMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
