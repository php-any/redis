package v9

import (
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type PubSubChannelWithSubscriptionsMethod struct {
	source *v9src.PubSub
}

func (h *PubSubChannelWithSubscriptionsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	param0 := make([]v9src.ChannelOption, 0)
	v, _ := ctx.GetIndexValue(0)
	if av, ok := v.(*data.ArrayValue); ok {
		for _, avv := range av.Value {
			if vv, err := utils.Convert[v9src.ChannelOption](avv); err == nil {
				param0 = append(param0, vv)
			}
		}
	}

	ret0 := h.source.ChannelWithSubscriptions(param0...)
	return data.NewAnyValue(ret0), nil
}

func (h *PubSubChannelWithSubscriptionsMethod) GetName() string { return "channelWithSubscriptions" }
func (h *PubSubChannelWithSubscriptionsMethod) GetModifier() data.Modifier {
	return data.ModifierPublic
}
func (h *PubSubChannelWithSubscriptionsMethod) GetIsStatic() bool { return true }
func (h *PubSubChannelWithSubscriptionsMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param0", 0, nil, nil),
	}
}
func (h *PubSubChannelWithSubscriptionsMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param0", 0, nil),
	}
}
func (h *PubSubChannelWithSubscriptionsMethod) GetReturnType() data.Types {
	return data.NewBaseType("void")
}
