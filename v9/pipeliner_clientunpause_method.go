package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type PipelinerClientUnpauseMethod struct {
	source v9src.Pipeliner
}

func (h *PipelinerClientUnpauseMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.ClientUnpause(ctx.GoContext())
	return data.NewClassValue(NewBoolCmdClassFrom(ret0), ctx), nil
}

func (h *PipelinerClientUnpauseMethod) GetName() string            { return "clientUnpause" }
func (h *PipelinerClientUnpauseMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *PipelinerClientUnpauseMethod) GetIsStatic() bool          { return true }
func (h *PipelinerClientUnpauseMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *PipelinerClientUnpauseMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *PipelinerClientUnpauseMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
