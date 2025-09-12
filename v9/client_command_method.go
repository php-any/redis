package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ClientCommandMethod struct {
	source *v9src.Client
}

func (h *ClientCommandMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.Command(ctx.GoContext())
	return data.NewClassValue(NewCommandsInfoCmdClassFrom(ret0), ctx), nil
}

func (h *ClientCommandMethod) GetName() string            { return "command" }
func (h *ClientCommandMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ClientCommandMethod) GetIsStatic() bool          { return true }
func (h *ClientCommandMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ClientCommandMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ClientCommandMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
