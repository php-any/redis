package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type PipelinerShutdownMethod struct {
	source v9src.Pipeliner
}

func (h *PipelinerShutdownMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.Shutdown(ctx.GoContext())
	return data.NewClassValue(NewStatusCmdClassFrom(ret0), ctx), nil
}

func (h *PipelinerShutdownMethod) GetName() string            { return "shutdown" }
func (h *PipelinerShutdownMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *PipelinerShutdownMethod) GetIsStatic() bool          { return true }
func (h *PipelinerShutdownMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *PipelinerShutdownMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *PipelinerShutdownMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
