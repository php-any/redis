package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type PubSubReceiveMessageMethod struct {
	source *v9src.PubSub
}

func (h *PubSubReceiveMessageMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0, ret1 := h.source.ReceiveMessage(ctx.GoContext())
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *PubSubReceiveMessageMethod) GetName() string            { return "receiveMessage" }
func (h *PubSubReceiveMessageMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *PubSubReceiveMessageMethod) GetIsStatic() bool          { return true }
func (h *PubSubReceiveMessageMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *PubSubReceiveMessageMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *PubSubReceiveMessageMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
