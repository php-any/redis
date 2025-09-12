package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ClientQuitMethod struct {
	source *v9src.Client
}

func (h *ClientQuitMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.Quit(ctx.GoContext())
	return data.NewClassValue(NewStatusCmdClassFrom(ret0), ctx), nil
}

func (h *ClientQuitMethod) GetName() string            { return "quit" }
func (h *ClientQuitMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ClientQuitMethod) GetIsStatic() bool          { return true }
func (h *ClientQuitMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ClientQuitMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ClientQuitMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
