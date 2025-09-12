package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type ClientTSMRevRangeWithArgsMethod struct {
	source *v9src.Client
}

func (h *ClientTSMRevRangeWithArgsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[int](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}
	param2, err := utils.ConvertFromIndex[int](ctx, 1)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}
	param3, err := utils.ConvertFromIndex[[]string](ctx, 2)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}
	param4, err := utils.ConvertFromIndex[*v9src.TSMRevRangeOptions](ctx, 3)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.TSMRevRangeWithArgs(ctx.GoContext(), param1, param2, param3, param4)
	return data.NewClassValue(NewMapStringSliceInterfaceCmdClassFrom(ret0), ctx), nil
}

func (h *ClientTSMRevRangeWithArgsMethod) GetName() string            { return "tSMRevRangeWithArgs" }
func (h *ClientTSMRevRangeWithArgsMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ClientTSMRevRangeWithArgsMethod) GetIsStatic() bool          { return true }
func (h *ClientTSMRevRangeWithArgsMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
		node.NewParameter(nil, "param2", 1, nil, nil),
		node.NewParameter(nil, "param3", 2, nil, nil),
		node.NewParameter(nil, "param4", 3, nil, nil),
	}
}
func (h *ClientTSMRevRangeWithArgsMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
		node.NewVariable(nil, "param2", 1, nil),
		node.NewVariable(nil, "param3", 2, nil),
		node.NewVariable(nil, "param4", 3, nil),
	}
}
func (h *ClientTSMRevRangeWithArgsMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
