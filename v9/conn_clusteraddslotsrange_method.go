package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type ConnClusterAddSlotsRangeMethod struct {
	source *v9src.Conn
}

func (h *ConnClusterAddSlotsRangeMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[int](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}
	param2, err := utils.ConvertFromIndex[int](ctx, 1)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.ClusterAddSlotsRange(ctx.GoContext(), param1, param2)
	return data.NewClassValue(NewStatusCmdClassFrom(ret0), ctx), nil
}

func (h *ConnClusterAddSlotsRangeMethod) GetName() string            { return "clusterAddSlotsRange" }
func (h *ConnClusterAddSlotsRangeMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ConnClusterAddSlotsRangeMethod) GetIsStatic() bool          { return true }
func (h *ConnClusterAddSlotsRangeMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
		node.NewParameter(nil, "param2", 1, nil, nil),
	}
}
func (h *ConnClusterAddSlotsRangeMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
		node.NewVariable(nil, "param2", 1, nil),
	}
}
func (h *ConnClusterAddSlotsRangeMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
