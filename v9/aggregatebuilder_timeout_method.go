package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type AggregateBuilderTimeoutMethod struct {
	source *v9src.AggregateBuilder
}

func (h *AggregateBuilderTimeoutMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param0, err := utils.ConvertFromIndex[int](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.Timeout(param0)
	return data.NewClassValue(NewAggregateBuilderClassFrom(ret0), ctx), nil
}

func (h *AggregateBuilderTimeoutMethod) GetName() string            { return "timeout" }
func (h *AggregateBuilderTimeoutMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *AggregateBuilderTimeoutMethod) GetIsStatic() bool          { return true }
func (h *AggregateBuilderTimeoutMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param0", 0, nil, nil),
	}
}
func (h *AggregateBuilderTimeoutMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param0", 0, nil),
	}
}
func (h *AggregateBuilderTimeoutMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
