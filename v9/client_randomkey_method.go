package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ClientRandomKeyMethod struct {
	source *v9src.Client
}

func (h *ClientRandomKeyMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.RandomKey(ctx.GoContext())
	return data.NewClassValue(NewStringCmdClassFrom(ret0), ctx), nil
}

func (h *ClientRandomKeyMethod) GetName() string            { return "randomKey" }
func (h *ClientRandomKeyMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ClientRandomKeyMethod) GetIsStatic() bool          { return true }
func (h *ClientRandomKeyMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ClientRandomKeyMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ClientRandomKeyMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
