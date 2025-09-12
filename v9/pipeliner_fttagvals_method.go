package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type PipelinerFTTagValsMethod struct {
	source v9src.Pipeliner
}

func (h *PipelinerFTTagValsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[string](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}
	param2, err := utils.ConvertFromIndex[string](ctx, 1)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.FTTagVals(ctx.GoContext(), param1, param2)
	return data.NewClassValue(NewStringSliceCmdClassFrom(ret0), ctx), nil
}

func (h *PipelinerFTTagValsMethod) GetName() string            { return "fTTagVals" }
func (h *PipelinerFTTagValsMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *PipelinerFTTagValsMethod) GetIsStatic() bool          { return true }
func (h *PipelinerFTTagValsMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
		node.NewParameter(nil, "param2", 1, nil, nil),
	}
}
func (h *PipelinerFTTagValsMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
		node.NewVariable(nil, "param2", 1, nil),
	}
}
func (h *PipelinerFTTagValsMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
