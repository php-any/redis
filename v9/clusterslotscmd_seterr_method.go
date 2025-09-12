package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type ClusterSlotsCmdSetErrMethod struct {
	source *v9src.ClusterSlotsCmd
}

func (h *ClusterSlotsCmdSetErrMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param0, err := utils.ConvertFromIndex[error](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	h.source.SetErr(param0)
	return nil, nil
}

func (h *ClusterSlotsCmdSetErrMethod) GetName() string            { return "setErr" }
func (h *ClusterSlotsCmdSetErrMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ClusterSlotsCmdSetErrMethod) GetIsStatic() bool          { return true }
func (h *ClusterSlotsCmdSetErrMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param0", 0, nil, nil),
	}
}
func (h *ClusterSlotsCmdSetErrMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param0", 0, nil),
	}
}
func (h *ClusterSlotsCmdSetErrMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
