package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type PipelinerBitPosSpanMethod struct {
	source v9src.Pipeliner
}

func (h *PipelinerBitPosSpanMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[string](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}
	param2, err := utils.ConvertFromIndex[int8](ctx, 1)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}
	param3, err := utils.ConvertFromIndex[int64](ctx, 2)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}
	param4, err := utils.ConvertFromIndex[int64](ctx, 3)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}
	param5, err := utils.ConvertFromIndex[string](ctx, 4)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.BitPosSpan(ctx.GoContext(), param1, param2, param3, param4, param5)
	return data.NewClassValue(NewIntCmdClassFrom(ret0), ctx), nil
}

func (h *PipelinerBitPosSpanMethod) GetName() string            { return "bitPosSpan" }
func (h *PipelinerBitPosSpanMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *PipelinerBitPosSpanMethod) GetIsStatic() bool          { return true }
func (h *PipelinerBitPosSpanMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
		node.NewParameter(nil, "param2", 1, nil, nil),
		node.NewParameter(nil, "param3", 2, nil, nil),
		node.NewParameter(nil, "param4", 3, nil, nil),
		node.NewParameter(nil, "param5", 4, nil, nil),
	}
}
func (h *PipelinerBitPosSpanMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
		node.NewVariable(nil, "param2", 1, nil),
		node.NewVariable(nil, "param3", 2, nil),
		node.NewVariable(nil, "param4", 3, nil),
		node.NewVariable(nil, "param5", 4, nil),
	}
}
func (h *PipelinerBitPosSpanMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
