package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type PipelinerZInterWithScoresMethod struct {
	source v9src.Pipeliner
}

func (h *PipelinerZInterWithScoresMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[*v9src.ZStore](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.ZInterWithScores(ctx.GoContext(), param1)
	return data.NewClassValue(NewZSliceCmdClassFrom(ret0), ctx), nil
}

func (h *PipelinerZInterWithScoresMethod) GetName() string            { return "zInterWithScores" }
func (h *PipelinerZInterWithScoresMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *PipelinerZInterWithScoresMethod) GetIsStatic() bool          { return true }
func (h *PipelinerZInterWithScoresMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
	}
}
func (h *PipelinerZInterWithScoresMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
	}
}
func (h *PipelinerZInterWithScoresMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
