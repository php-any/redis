package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type AggregateBuilderApplyMethod struct {
	source *v9src.AggregateBuilder
}

func (h *AggregateBuilderApplyMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param0, err := utils.ConvertFromIndex[string](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	param1 := make([]string, 0)
	v, _ := ctx.GetIndexValue(1)
	if av, ok := v.(*data.ArrayValue); ok {
		for _, avv := range av.Value {
			if vv, err := utils.Convert[string](avv); err == nil {
				param1 = append(param1, vv)
			}
		}
	}

	ret0 := h.source.Apply(param0, param1...)
	return data.NewClassValue(NewAggregateBuilderClassFrom(ret0), ctx), nil
}

func (h *AggregateBuilderApplyMethod) GetName() string            { return "apply" }
func (h *AggregateBuilderApplyMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *AggregateBuilderApplyMethod) GetIsStatic() bool          { return true }
func (h *AggregateBuilderApplyMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param0", 0, nil, nil),
		node.NewParameter(nil, "param1", 1, nil, nil),
	}
}
func (h *AggregateBuilderApplyMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param0", 0, nil),
		node.NewVariable(nil, "param1", 1, nil),
	}
}
func (h *AggregateBuilderApplyMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
