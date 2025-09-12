package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type ConnZRangeArgsWithScoresMethod struct {
	source *v9src.Conn
}

func (h *ConnZRangeArgsWithScoresMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[v9src.ZRangeArgs](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.ZRangeArgsWithScores(ctx.GoContext(), param1)
	return data.NewClassValue(NewZSliceCmdClassFrom(ret0), ctx), nil
}

func (h *ConnZRangeArgsWithScoresMethod) GetName() string            { return "zRangeArgsWithScores" }
func (h *ConnZRangeArgsWithScoresMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ConnZRangeArgsWithScoresMethod) GetIsStatic() bool          { return true }
func (h *ConnZRangeArgsWithScoresMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
	}
}
func (h *ConnZRangeArgsWithScoresMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
	}
}
func (h *ConnZRangeArgsWithScoresMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
