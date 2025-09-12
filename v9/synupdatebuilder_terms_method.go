package v9

import (
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type SynUpdateBuilderTermsMethod struct {
	source *v9src.SynUpdateBuilder
}

func (h *SynUpdateBuilderTermsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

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

	ret0 := h.source.Terms(param0...)
	return data.NewClassValue(NewSynUpdateBuilderClassFrom(ret0), ctx), nil
}

func (h *SynUpdateBuilderTermsMethod) GetName() string            { return "terms" }
func (h *SynUpdateBuilderTermsMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *SynUpdateBuilderTermsMethod) GetIsStatic() bool          { return true }
func (h *SynUpdateBuilderTermsMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param0", 0, nil, nil),
	}
}
func (h *SynUpdateBuilderTermsMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param0", 0, nil),
	}
}
func (h *SynUpdateBuilderTermsMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
