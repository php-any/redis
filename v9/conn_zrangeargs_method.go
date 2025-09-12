package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type ConnZRangeArgsMethod struct {
	source *v9src.Conn
}

func (h *ConnZRangeArgsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[v9src.ZRangeArgs](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.ZRangeArgs(ctx.GoContext(), param1)
	return data.NewClassValue(NewStringSliceCmdClassFrom(ret0), ctx), nil
}

func (h *ConnZRangeArgsMethod) GetName() string            { return "zRangeArgs" }
func (h *ConnZRangeArgsMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ConnZRangeArgsMethod) GetIsStatic() bool          { return true }
func (h *ConnZRangeArgsMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
	}
}
func (h *ConnZRangeArgsMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
	}
}
func (h *ConnZRangeArgsMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
