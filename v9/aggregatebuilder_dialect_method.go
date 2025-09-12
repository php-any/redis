package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type AggregateBuilderDialectMethod struct {
	source *v9src.AggregateBuilder
}

func (h *AggregateBuilderDialectMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param0, err := utils.ConvertFromIndex[int](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.Dialect(param0)
	return data.NewClassValue(NewAggregateBuilderClassFrom(ret0), ctx), nil
}

func (h *AggregateBuilderDialectMethod) GetName() string            { return "dialect" }
func (h *AggregateBuilderDialectMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *AggregateBuilderDialectMethod) GetIsStatic() bool          { return true }
func (h *AggregateBuilderDialectMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param0", 0, nil, nil),
	}
}
func (h *AggregateBuilderDialectMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param0", 0, nil),
	}
}
func (h *AggregateBuilderDialectMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
