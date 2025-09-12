package v9

import (
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type CreateIndexBuilderStopWordsMethod struct {
	source *v9src.CreateIndexBuilder
}

func (h *CreateIndexBuilderStopWordsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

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

	ret0 := h.source.StopWords(param0...)
	return data.NewClassValue(NewCreateIndexBuilderClassFrom(ret0), ctx), nil
}

func (h *CreateIndexBuilderStopWordsMethod) GetName() string            { return "stopWords" }
func (h *CreateIndexBuilderStopWordsMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *CreateIndexBuilderStopWordsMethod) GetIsStatic() bool          { return true }
func (h *CreateIndexBuilderStopWordsMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param0", 0, nil, nil),
	}
}
func (h *CreateIndexBuilderStopWordsMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param0", 0, nil),
	}
}
func (h *CreateIndexBuilderStopWordsMethod) GetReturnType() data.Types {
	return data.NewBaseType("void")
}
