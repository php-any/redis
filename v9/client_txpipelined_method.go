package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type ClientTxPipelinedMethod struct {
	source *v9src.Client
}

func (h *ClientTxPipelinedMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[func(v9src.Pipeliner) error](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0, ret1 := h.source.TxPipelined(ctx.GoContext(), param1)
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *ClientTxPipelinedMethod) GetName() string            { return "txPipelined" }
func (h *ClientTxPipelinedMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ClientTxPipelinedMethod) GetIsStatic() bool          { return true }
func (h *ClientTxPipelinedMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
	}
}
func (h *ClientTxPipelinedMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
	}
}
func (h *ClientTxPipelinedMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
