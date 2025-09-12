package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type ClientNewCreateIndexBuilderMethod struct {
	source *v9src.Client
}

func (h *ClientNewCreateIndexBuilderMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[string](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.NewCreateIndexBuilder(ctx.GoContext(), param1)
	return data.NewClassValue(NewCreateIndexBuilderClassFrom(ret0), ctx), nil
}

func (h *ClientNewCreateIndexBuilderMethod) GetName() string            { return "newCreateIndexBuilder" }
func (h *ClientNewCreateIndexBuilderMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ClientNewCreateIndexBuilderMethod) GetIsStatic() bool          { return true }
func (h *ClientNewCreateIndexBuilderMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
	}
}
func (h *ClientNewCreateIndexBuilderMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
	}
}
func (h *ClientNewCreateIndexBuilderMethod) GetReturnType() data.Types {
	return data.NewBaseType("void")
}
