package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type ClientProcessMethod struct {
	source *v9src.Client
}

func (h *ClientProcessMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[v9src.Cmder](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.Process(ctx.GoContext(), param1)
	return data.NewAnyValue(ret0), nil
}

func (h *ClientProcessMethod) GetName() string            { return "process" }
func (h *ClientProcessMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ClientProcessMethod) GetIsStatic() bool          { return true }
func (h *ClientProcessMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
	}
}
func (h *ClientProcessMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
	}
}
func (h *ClientProcessMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
