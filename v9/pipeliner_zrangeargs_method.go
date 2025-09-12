package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type PipelinerZRangeArgsMethod struct {
	source v9src.Pipeliner
}

func (h *PipelinerZRangeArgsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[v9src.ZRangeArgs](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.ZRangeArgs(ctx.GoContext(), param1)
	return data.NewClassValue(NewStringSliceCmdClassFrom(ret0), ctx), nil
}

func (h *PipelinerZRangeArgsMethod) GetName() string            { return "zRangeArgs" }
func (h *PipelinerZRangeArgsMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *PipelinerZRangeArgsMethod) GetIsStatic() bool          { return true }
func (h *PipelinerZRangeArgsMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
	}
}
func (h *PipelinerZRangeArgsMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
	}
}
func (h *PipelinerZRangeArgsMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
