package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type ConnZInterWithScoresMethod struct {
	source *v9src.Conn
}

func (h *ConnZInterWithScoresMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[*v9src.ZStore](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.ZInterWithScores(ctx.GoContext(), param1)
	return data.NewClassValue(NewZSliceCmdClassFrom(ret0), ctx), nil
}

func (h *ConnZInterWithScoresMethod) GetName() string            { return "zInterWithScores" }
func (h *ConnZInterWithScoresMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ConnZInterWithScoresMethod) GetIsStatic() bool          { return true }
func (h *ConnZInterWithScoresMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
	}
}
func (h *ConnZInterWithScoresMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
	}
}
func (h *ConnZInterWithScoresMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
