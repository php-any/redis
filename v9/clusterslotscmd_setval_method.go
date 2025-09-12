package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type ClusterSlotsCmdSetValMethod struct {
	source *v9src.ClusterSlotsCmd
}

func (h *ClusterSlotsCmdSetValMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param0, err := utils.ConvertFromIndex[[]v9src.ClusterSlot](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	h.source.SetVal(param0)
	return nil, nil
}

func (h *ClusterSlotsCmdSetValMethod) GetName() string            { return "setVal" }
func (h *ClusterSlotsCmdSetValMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ClusterSlotsCmdSetValMethod) GetIsStatic() bool          { return true }
func (h *ClusterSlotsCmdSetValMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param0", 0, nil, nil),
	}
}
func (h *ClusterSlotsCmdSetValMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param0", 0, nil),
	}
}
func (h *ClusterSlotsCmdSetValMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
