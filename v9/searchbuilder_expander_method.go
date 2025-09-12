package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type SearchBuilderExpanderMethod struct {
	source *v9src.SearchBuilder
}

func (h *SearchBuilderExpanderMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param0, err := utils.ConvertFromIndex[string](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.Expander(param0)
	return data.NewClassValue(NewSearchBuilderClassFrom(ret0), ctx), nil
}

func (h *SearchBuilderExpanderMethod) GetName() string            { return "expander" }
func (h *SearchBuilderExpanderMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *SearchBuilderExpanderMethod) GetIsStatic() bool          { return true }
func (h *SearchBuilderExpanderMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param0", 0, nil, nil),
	}
}
func (h *SearchBuilderExpanderMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param0", 0, nil),
	}
}
func (h *SearchBuilderExpanderMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
