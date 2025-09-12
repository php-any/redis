package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type AggregateBuilderReduceAsMethod struct {
	source *v9src.AggregateBuilder
}

func (h *AggregateBuilderReduceAsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param0Temp, err := utils.ConvertFromIndex[int](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}
	param0 := v9src.SearchAggregator(param0Temp)
	param1, err := utils.ConvertFromIndex[string](ctx, 1)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	param2 := make([]interface{}, 0)
	v, _ := ctx.GetIndexValue(2)
	if av, ok := v.(*data.ArrayValue); ok {
		for _, avv := range av.Value {
			switch vv := avv.(type) {
			case data.GetSource:
				param2 = append(param2, vv.GetSource())
			case *data.ClassValue:
				if p, ok := vv.Class.(data.GetSource); ok {
					param2 = append(param2, p.GetSource())
				} else {
					param2 = append(param2, vv)
				}
			case *data.AnyValue:
				param2 = append(param2, vv.Value)
			default:
				param2 = append(param2, avv)
			}
		}
	}

	ret0 := h.source.ReduceAs(param0, param1, param2...)
	return data.NewClassValue(NewAggregateBuilderClassFrom(ret0), ctx), nil
}

func (h *AggregateBuilderReduceAsMethod) GetName() string            { return "reduceAs" }
func (h *AggregateBuilderReduceAsMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *AggregateBuilderReduceAsMethod) GetIsStatic() bool          { return true }
func (h *AggregateBuilderReduceAsMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param0", 0, nil, nil),
		node.NewParameter(nil, "param1", 1, nil, nil),
		node.NewParameter(nil, "param2", 2, nil, nil),
	}
}
func (h *AggregateBuilderReduceAsMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param0", 0, nil),
		node.NewVariable(nil, "param1", 1, nil),
		node.NewVariable(nil, "param2", 2, nil),
	}
}
func (h *AggregateBuilderReduceAsMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
