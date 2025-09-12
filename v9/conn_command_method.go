package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ConnCommandMethod struct {
	source *v9src.Conn
}

func (h *ConnCommandMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.Command(ctx.GoContext())
	return data.NewClassValue(NewCommandsInfoCmdClassFrom(ret0), ctx), nil
}

func (h *ConnCommandMethod) GetName() string            { return "command" }
func (h *ConnCommandMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ConnCommandMethod) GetIsStatic() bool          { return true }
func (h *ConnCommandMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ConnCommandMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ConnCommandMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
