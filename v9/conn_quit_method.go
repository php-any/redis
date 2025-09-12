package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ConnQuitMethod struct {
	source *v9src.Conn
}

func (h *ConnQuitMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.Quit(ctx.GoContext())
	return data.NewClassValue(NewStatusCmdClassFrom(ret0), ctx), nil
}

func (h *ConnQuitMethod) GetName() string            { return "quit" }
func (h *ConnQuitMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ConnQuitMethod) GetIsStatic() bool          { return true }
func (h *ConnQuitMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ConnQuitMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ConnQuitMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
