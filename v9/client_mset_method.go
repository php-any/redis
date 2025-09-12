package v9

import (
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type ClientMSetMethod struct {
	source *v9src.Client
}

func (h *ClientMSetMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	param1 := make([]interface{}, 0)
	v, _ := ctx.GetIndexValue(0)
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

	ret0 := h.source.MSet(ctx.GoContext(), param1...)
	return data.NewClassValue(NewStatusCmdClassFrom(ret0), ctx), nil
}

func (h *ClientMSetMethod) GetName() string            { return "mSet" }
func (h *ClientMSetMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ClientMSetMethod) GetIsStatic() bool          { return true }
func (h *ClientMSetMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
	}
}
func (h *ClientMSetMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
	}
}
func (h *ClientMSetMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
