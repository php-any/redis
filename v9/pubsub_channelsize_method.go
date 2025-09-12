package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type PubSubChannelSizeMethod struct {
	source *v9src.PubSub
}

func (h *PubSubChannelSizeMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param0, err := utils.ConvertFromIndex[int](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.ChannelSize(param0)
	return data.NewAnyValue(ret0), nil
}

func (h *PubSubChannelSizeMethod) GetName() string            { return "channelSize" }
func (h *PubSubChannelSizeMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *PubSubChannelSizeMethod) GetIsStatic() bool          { return true }
func (h *PubSubChannelSizeMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param0", 0, nil, nil),
	}
}
func (h *PubSubChannelSizeMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param0", 0, nil),
	}
}
func (h *PubSubChannelSizeMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
