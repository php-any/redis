package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type PubSubReceiveMethod struct {
	source *v9src.PubSub
}

func (h *PubSubReceiveMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0, ret1 := h.source.Receive(ctx.GoContext())
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *PubSubReceiveMethod) GetName() string            { return "receive" }
func (h *PubSubReceiveMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *PubSubReceiveMethod) GetIsStatic() bool          { return true }
func (h *PubSubReceiveMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *PubSubReceiveMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *PubSubReceiveMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
