package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type AggregateBuilderFilterMethod struct {
	source *v9src.AggregateBuilder
}

func (h *AggregateBuilderFilterMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param0, err := utils.ConvertFromIndex[string](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.Filter(param0)
	return data.NewClassValue(NewAggregateBuilderClassFrom(ret0), ctx), nil
}

func (h *AggregateBuilderFilterMethod) GetName() string            { return "filter" }
func (h *AggregateBuilderFilterMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *AggregateBuilderFilterMethod) GetIsStatic() bool          { return true }
func (h *AggregateBuilderFilterMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param0", 0, nil, nil),
	}
}
func (h *AggregateBuilderFilterMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param0", 0, nil),
	}
}
func (h *AggregateBuilderFilterMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
