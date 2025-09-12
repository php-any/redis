package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type ConnIncrByFloatMethod struct {
	source *v9src.Conn
}

func (h *ConnIncrByFloatMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[string](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}
	param2, err := utils.ConvertFromIndex[float64](ctx, 1)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.IncrByFloat(ctx.GoContext(), param1, param2)
	return data.NewClassValue(NewFloatCmdClassFrom(ret0), ctx), nil
}

func (h *ConnIncrByFloatMethod) GetName() string            { return "incrByFloat" }
func (h *ConnIncrByFloatMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ConnIncrByFloatMethod) GetIsStatic() bool          { return true }
func (h *ConnIncrByFloatMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
		node.NewParameter(nil, "param2", 1, nil, nil),
	}
}
func (h *ConnIncrByFloatMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
		node.NewVariable(nil, "param2", 1, nil),
	}
}
func (h *ConnIncrByFloatMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
