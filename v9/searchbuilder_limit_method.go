package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type SearchBuilderLimitMethod struct {
	source *v9src.SearchBuilder
}

func (h *SearchBuilderLimitMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param0, err := utils.ConvertFromIndex[int](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}
	param1, err := utils.ConvertFromIndex[int](ctx, 1)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.Limit(param0, param1)
	return data.NewClassValue(NewSearchBuilderClassFrom(ret0), ctx), nil
}

func (h *SearchBuilderLimitMethod) GetName() string            { return "limit" }
func (h *SearchBuilderLimitMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *SearchBuilderLimitMethod) GetIsStatic() bool          { return true }
func (h *SearchBuilderLimitMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param0", 0, nil, nil),
		node.NewParameter(nil, "param1", 1, nil, nil),
	}
}
func (h *SearchBuilderLimitMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param0", 0, nil),
		node.NewVariable(nil, "param1", 1, nil),
	}
}
func (h *SearchBuilderLimitMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
