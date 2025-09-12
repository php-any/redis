package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type ConnZRankMethod struct {
	source *v9src.Conn
}

func (h *ConnZRankMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[string](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}
	param2, err := utils.ConvertFromIndex[string](ctx, 1)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.ZRank(ctx.GoContext(), param1, param2)
	return data.NewClassValue(NewIntCmdClassFrom(ret0), ctx), nil
}

func (h *ConnZRankMethod) GetName() string            { return "zRank" }
func (h *ConnZRankMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ConnZRankMethod) GetIsStatic() bool          { return true }
func (h *ConnZRankMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
		node.NewParameter(nil, "param2", 1, nil, nil),
	}
}
func (h *ConnZRankMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
		node.NewVariable(nil, "param2", 1, nil),
	}
}
func (h *ConnZRankMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
