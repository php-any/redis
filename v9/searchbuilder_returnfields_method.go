package v9

import (
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type SearchBuilderReturnFieldsMethod struct {
	source *v9src.SearchBuilder
}

func (h *SearchBuilderReturnFieldsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	param0 := make([]string, 0)
	v, _ := ctx.GetIndexValue(0)
	if av, ok := v.(*data.ArrayValue); ok {
		for _, avv := range av.Value {
			if vv, err := utils.Convert[string](avv); err == nil {
				param0 = append(param0, vv)
			}
		}
	}

	ret0 := h.source.ReturnFields(param0...)
	return data.NewClassValue(NewSearchBuilderClassFrom(ret0), ctx), nil
}

func (h *SearchBuilderReturnFieldsMethod) GetName() string            { return "returnFields" }
func (h *SearchBuilderReturnFieldsMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *SearchBuilderReturnFieldsMethod) GetIsStatic() bool          { return true }
func (h *SearchBuilderReturnFieldsMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param0", 0, nil, nil),
	}
}
func (h *SearchBuilderReturnFieldsMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param0", 0, nil),
	}
}
func (h *SearchBuilderReturnFieldsMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
