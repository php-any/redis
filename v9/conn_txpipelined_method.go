package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type ConnTxPipelinedMethod struct {
	source *v9src.Conn
}

func (h *ConnTxPipelinedMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[func(v9src.Pipeliner) error](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0, ret1 := h.source.TxPipelined(ctx.GoContext(), param1)
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *ConnTxPipelinedMethod) GetName() string            { return "txPipelined" }
func (h *ConnTxPipelinedMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ConnTxPipelinedMethod) GetIsStatic() bool          { return true }
func (h *ConnTxPipelinedMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
	}
}
func (h *ConnTxPipelinedMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
	}
}
func (h *ConnTxPipelinedMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
