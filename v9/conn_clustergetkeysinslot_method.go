package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type ConnClusterGetKeysInSlotMethod struct {
	source *v9src.Conn
}

func (h *ConnClusterGetKeysInSlotMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[int](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}
	param2, err := utils.ConvertFromIndex[int](ctx, 1)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.ClusterGetKeysInSlot(ctx.GoContext(), param1, param2)
	return data.NewClassValue(NewStringSliceCmdClassFrom(ret0), ctx), nil
}

func (h *ConnClusterGetKeysInSlotMethod) GetName() string            { return "clusterGetKeysInSlot" }
func (h *ConnClusterGetKeysInSlotMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ConnClusterGetKeysInSlotMethod) GetIsStatic() bool          { return true }
func (h *ConnClusterGetKeysInSlotMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
		node.NewParameter(nil, "param2", 1, nil, nil),
	}
}
func (h *ConnClusterGetKeysInSlotMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
		node.NewVariable(nil, "param2", 1, nil),
	}
}
func (h *ConnClusterGetKeysInSlotMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
