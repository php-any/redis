package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type ClientNewSpellCheckBuilderMethod struct {
	source *v9src.Client
}

func (h *ClientNewSpellCheckBuilderMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[string](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}
	param2, err := utils.ConvertFromIndex[string](ctx, 1)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.NewSpellCheckBuilder(ctx.GoContext(), param1, param2)
	return data.NewClassValue(NewSpellCheckBuilderClassFrom(ret0), ctx), nil
}

func (h *ClientNewSpellCheckBuilderMethod) GetName() string            { return "newSpellCheckBuilder" }
func (h *ClientNewSpellCheckBuilderMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ClientNewSpellCheckBuilderMethod) GetIsStatic() bool          { return true }
func (h *ClientNewSpellCheckBuilderMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
		node.NewParameter(nil, "param2", 1, nil, nil),
	}
}
func (h *ClientNewSpellCheckBuilderMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
		node.NewVariable(nil, "param2", 1, nil),
	}
}
func (h *ClientNewSpellCheckBuilderMethod) GetReturnType() data.Types {
	return data.NewBaseType("void")
}
