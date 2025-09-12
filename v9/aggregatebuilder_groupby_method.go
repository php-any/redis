package v9

import (
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type AggregateBuilderGroupByMethod struct {
	source *v9src.AggregateBuilder
}

func (h *AggregateBuilderGroupByMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	param0 := make([]interface{}, 0)
	v, _ := ctx.GetIndexValue(0)
	if av, ok := v.(*data.ArrayValue); ok {
		for _, avv := range av.Value {
			switch vv := avv.(type) {
			case data.GetSource:
				param0 = append(param0, vv.GetSource())
			case *data.ClassValue:
				if p, ok := vv.Class.(data.GetSource); ok {
					param0 = append(param0, p.GetSource())
				} else {
					param0 = append(param0, vv)
				}
			case *data.AnyValue:
				param0 = append(param0, vv.Value)
			default:
				param0 = append(param0, avv)
			}
		}
	}

	ret0 := h.source.GroupBy(param0...)
	return data.NewClassValue(NewAggregateBuilderClassFrom(ret0), ctx), nil
}

func (h *AggregateBuilderGroupByMethod) GetName() string            { return "groupBy" }
func (h *AggregateBuilderGroupByMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *AggregateBuilderGroupByMethod) GetIsStatic() bool          { return true }
func (h *AggregateBuilderGroupByMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param0", 0, nil, nil),
	}
}
func (h *AggregateBuilderGroupByMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param0", 0, nil),
	}
}
func (h *AggregateBuilderGroupByMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
