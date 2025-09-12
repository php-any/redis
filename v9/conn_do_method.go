package v9

import (
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type ConnDoMethod struct {
	source *v9src.Conn
}

func (h *ConnDoMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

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

	ret0 := h.source.Do(ctx.GoContext(), param1...)
	return data.NewClassValue(NewCmdClassFrom(ret0), ctx), nil
}

func (h *ConnDoMethod) GetName() string            { return "do" }
func (h *ConnDoMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ConnDoMethod) GetIsStatic() bool          { return true }
func (h *ConnDoMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
	}
}
func (h *ConnDoMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
	}
}
func (h *ConnDoMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
