package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type AggregateBuilderReduceMethod struct {
	source *v9src.AggregateBuilder
}

func (h *AggregateBuilderReduceMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param0Temp, err := utils.ConvertFromIndex[int](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}
	param0 := v9src.SearchAggregator(param0Temp)

	param1 := make([]interface{}, 0)
	v, _ := ctx.GetIndexValue(1)
	if av, ok := v.(*data.ArrayValue); ok {
		for _, avv := range av.Value {
			switch vv := avv.(type) {
			case data.GetSource:
				param1 = append(param1, vv.GetSource())
			case *data.ClassValue:
				if p, ok := vv.Class.(data.GetSource); ok {
					param1 = append(param1, p.GetSource())
				} else {
					param1 = append(param1, vv)
				}
			case *data.AnyValue:
				param1 = append(param1, vv.Value)
			default:
				param1 = append(param1, avv)
			}
		}
	}

	ret0 := h.source.Reduce(param0, param1...)
	return data.NewClassValue(NewAggregateBuilderClassFrom(ret0), ctx), nil
}

func (h *AggregateBuilderReduceMethod) GetName() string            { return "reduce" }
func (h *AggregateBuilderReduceMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *AggregateBuilderReduceMethod) GetIsStatic() bool          { return true }
func (h *AggregateBuilderReduceMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param0", 0, nil, nil),
		node.NewParameter(nil, "param1", 1, nil, nil),
	}
}
func (h *AggregateBuilderReduceMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param0", 0, nil),
		node.NewVariable(nil, "param1", 1, nil),
	}
}
func (h *AggregateBuilderReduceMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
