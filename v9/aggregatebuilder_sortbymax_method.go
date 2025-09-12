package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type AggregateBuilderSortByMaxMethod struct {
	source *v9src.AggregateBuilder
}

func (h *AggregateBuilderSortByMaxMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param0, err := utils.ConvertFromIndex[int](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.SortByMax(param0)
	return data.NewClassValue(NewAggregateBuilderClassFrom(ret0), ctx), nil
}

func (h *AggregateBuilderSortByMaxMethod) GetName() string            { return "sortByMax" }
func (h *AggregateBuilderSortByMaxMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *AggregateBuilderSortByMaxMethod) GetIsStatic() bool          { return true }
func (h *AggregateBuilderSortByMaxMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param0", 0, nil, nil),
	}
}
func (h *AggregateBuilderSortByMaxMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param0", 0, nil),
	}
}
func (h *AggregateBuilderSortByMaxMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
