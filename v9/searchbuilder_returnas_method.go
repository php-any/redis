package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type SearchBuilderReturnAsMethod struct {
	source *v9src.SearchBuilder
}

func (h *SearchBuilderReturnAsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param0, err := utils.ConvertFromIndex[string](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}
	param1, err := utils.ConvertFromIndex[string](ctx, 1)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.ReturnAs(param0, param1)
	return data.NewClassValue(NewSearchBuilderClassFrom(ret0), ctx), nil
}

func (h *SearchBuilderReturnAsMethod) GetName() string            { return "returnAs" }
func (h *SearchBuilderReturnAsMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *SearchBuilderReturnAsMethod) GetIsStatic() bool          { return true }
func (h *SearchBuilderReturnAsMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param0", 0, nil, nil),
		node.NewParameter(nil, "param1", 1, nil, nil),
	}
}
func (h *SearchBuilderReturnAsMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param0", 0, nil),
		node.NewVariable(nil, "param1", 1, nil),
	}
}
func (h *SearchBuilderReturnAsMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
