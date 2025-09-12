package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ClientTimeMethod struct {
	source *v9src.Client
}

func (h *ClientTimeMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.Time(ctx.GoContext())
	return data.NewClassValue(NewTimeCmdClassFrom(ret0), ctx), nil
}

func (h *ClientTimeMethod) GetName() string            { return "time" }
func (h *ClientTimeMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ClientTimeMethod) GetIsStatic() bool          { return true }
func (h *ClientTimeMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ClientTimeMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ClientTimeMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
