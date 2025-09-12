package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type ClientZRangeArgsWithScoresMethod struct {
	source *v9src.Client
}

func (h *ClientZRangeArgsWithScoresMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[v9src.ZRangeArgs](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.ZRangeArgsWithScores(ctx.GoContext(), param1)
	return data.NewClassValue(NewZSliceCmdClassFrom(ret0), ctx), nil
}

func (h *ClientZRangeArgsWithScoresMethod) GetName() string            { return "zRangeArgsWithScores" }
func (h *ClientZRangeArgsWithScoresMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ClientZRangeArgsWithScoresMethod) GetIsStatic() bool          { return true }
func (h *ClientZRangeArgsWithScoresMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
	}
}
func (h *ClientZRangeArgsWithScoresMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
	}
}
func (h *ClientZRangeArgsWithScoresMethod) GetReturnType() data.Types {
	return data.NewBaseType("void")
}
