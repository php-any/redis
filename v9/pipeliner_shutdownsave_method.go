package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type PipelinerShutdownSaveMethod struct {
	source v9src.Pipeliner
}

func (h *PipelinerShutdownSaveMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.ShutdownSave(ctx.GoContext())
	return data.NewClassValue(NewStatusCmdClassFrom(ret0), ctx), nil
}

func (h *PipelinerShutdownSaveMethod) GetName() string            { return "shutdownSave" }
func (h *PipelinerShutdownSaveMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *PipelinerShutdownSaveMethod) GetIsStatic() bool          { return true }
func (h *PipelinerShutdownSaveMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *PipelinerShutdownSaveMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *PipelinerShutdownSaveMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
