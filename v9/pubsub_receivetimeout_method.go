package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
	"time"
)

type PubSubReceiveTimeoutMethod struct {
	source *v9src.PubSub
}

func (h *PubSubReceiveTimeoutMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1Temp, err := utils.ConvertFromIndex[int64](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}
	param1 := time.Duration(param1Temp)

	ret0, ret1 := h.source.ReceiveTimeout(ctx.GoContext(), param1)
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *PubSubReceiveTimeoutMethod) GetName() string            { return "receiveTimeout" }
func (h *PubSubReceiveTimeoutMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *PubSubReceiveTimeoutMethod) GetIsStatic() bool          { return true }
func (h *PubSubReceiveTimeoutMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
	}
}
func (h *PubSubReceiveTimeoutMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
	}
}
func (h *PubSubReceiveTimeoutMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
