package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ConnShutdownNoSaveMethod struct {
	source *v9src.Conn
}

func (h *ConnShutdownNoSaveMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.ShutdownNoSave(ctx.GoContext())
	return data.NewClassValue(NewStatusCmdClassFrom(ret0), ctx), nil
}

func (h *ConnShutdownNoSaveMethod) GetName() string            { return "shutdownNoSave" }
func (h *ConnShutdownNoSaveMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ConnShutdownNoSaveMethod) GetIsStatic() bool          { return true }
func (h *ConnShutdownNoSaveMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ConnShutdownNoSaveMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ConnShutdownNoSaveMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
