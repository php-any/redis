package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type PipelinerShutdownNoSaveMethod struct {
	source v9src.Pipeliner
}

func (h *PipelinerShutdownNoSaveMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.ShutdownNoSave(ctx.GoContext())
	return data.NewClassValue(NewStatusCmdClassFrom(ret0), ctx), nil
}

func (h *PipelinerShutdownNoSaveMethod) GetName() string            { return "shutdownNoSave" }
func (h *PipelinerShutdownNoSaveMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *PipelinerShutdownNoSaveMethod) GetIsStatic() bool          { return true }
func (h *PipelinerShutdownNoSaveMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *PipelinerShutdownNoSaveMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *PipelinerShutdownNoSaveMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
