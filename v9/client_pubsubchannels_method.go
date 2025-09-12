package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type ClientPubSubChannelsMethod struct {
	source *v9src.Client
}

func (h *ClientPubSubChannelsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[string](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.PubSubChannels(ctx.GoContext(), param1)
	return data.NewClassValue(NewStringSliceCmdClassFrom(ret0), ctx), nil
}

func (h *ClientPubSubChannelsMethod) GetName() string            { return "pubSubChannels" }
func (h *ClientPubSubChannelsMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ClientPubSubChannelsMethod) GetIsStatic() bool          { return true }
func (h *ClientPubSubChannelsMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
	}
}
func (h *ClientPubSubChannelsMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
	}
}
func (h *ClientPubSubChannelsMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
