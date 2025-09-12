package v9

import (
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type PipelinerCommandGetKeysMethod struct {
	source v9src.Pipeliner
}

func (h *PipelinerCommandGetKeysMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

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

	ret0 := h.source.CommandGetKeys(ctx.GoContext(), param1...)
	return data.NewClassValue(NewStringSliceCmdClassFrom(ret0), ctx), nil
}

func (h *PipelinerCommandGetKeysMethod) GetName() string            { return "commandGetKeys" }
func (h *PipelinerCommandGetKeysMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *PipelinerCommandGetKeysMethod) GetIsStatic() bool          { return true }
func (h *PipelinerCommandGetKeysMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
	}
}
func (h *PipelinerCommandGetKeysMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
	}
}
func (h *PipelinerCommandGetKeysMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
