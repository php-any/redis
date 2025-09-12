package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type ConnTSRevRangeWithArgsMethod struct {
	source *v9src.Conn
}

func (h *ConnTSRevRangeWithArgsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[string](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}
	param2, err := utils.ConvertFromIndex[int](ctx, 1)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}
	param3, err := utils.ConvertFromIndex[int](ctx, 2)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}
	param4, err := utils.ConvertFromIndex[*v9src.TSRevRangeOptions](ctx, 3)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.TSRevRangeWithArgs(ctx.GoContext(), param1, param2, param3, param4)
	return data.NewClassValue(NewTSTimestampValueSliceCmdClassFrom(ret0), ctx), nil
}

func (h *ConnTSRevRangeWithArgsMethod) GetName() string            { return "tSRevRangeWithArgs" }
func (h *ConnTSRevRangeWithArgsMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ConnTSRevRangeWithArgsMethod) GetIsStatic() bool          { return true }
func (h *ConnTSRevRangeWithArgsMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
		node.NewParameter(nil, "param2", 1, nil, nil),
		node.NewParameter(nil, "param3", 2, nil, nil),
		node.NewParameter(nil, "param4", 3, nil, nil),
	}
}
func (h *ConnTSRevRangeWithArgsMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
		node.NewVariable(nil, "param2", 1, nil),
		node.NewVariable(nil, "param3", 2, nil),
		node.NewVariable(nil, "param4", 3, nil),
	}
}
func (h *ConnTSRevRangeWithArgsMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
