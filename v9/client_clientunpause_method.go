package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ClientClientUnpauseMethod struct {
	source *v9src.Client
}

func (h *ClientClientUnpauseMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.ClientUnpause(ctx.GoContext())
	return data.NewClassValue(NewBoolCmdClassFrom(ret0), ctx), nil
}

func (h *ClientClientUnpauseMethod) GetName() string            { return "clientUnpause" }
func (h *ClientClientUnpauseMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ClientClientUnpauseMethod) GetIsStatic() bool          { return true }
func (h *ClientClientUnpauseMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ClientClientUnpauseMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ClientClientUnpauseMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
