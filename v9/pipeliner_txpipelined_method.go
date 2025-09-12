package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type PipelinerTxPipelinedMethod struct {
	source v9src.Pipeliner
}

func (h *PipelinerTxPipelinedMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[func(v9src.Pipeliner) error](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0, ret1 := h.source.TxPipelined(ctx.GoContext(), param1)
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *PipelinerTxPipelinedMethod) GetName() string            { return "txPipelined" }
func (h *PipelinerTxPipelinedMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *PipelinerTxPipelinedMethod) GetIsStatic() bool          { return true }
func (h *PipelinerTxPipelinedMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
	}
}
func (h *PipelinerTxPipelinedMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
	}
}
func (h *PipelinerTxPipelinedMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
