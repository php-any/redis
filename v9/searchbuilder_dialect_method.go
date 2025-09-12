package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type SearchBuilderDialectMethod struct {
	source *v9src.SearchBuilder
}

func (h *SearchBuilderDialectMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param0, err := utils.ConvertFromIndex[int](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.Dialect(param0)
	return data.NewClassValue(NewSearchBuilderClassFrom(ret0), ctx), nil
}

func (h *SearchBuilderDialectMethod) GetName() string            { return "dialect" }
func (h *SearchBuilderDialectMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *SearchBuilderDialectMethod) GetIsStatic() bool          { return true }
func (h *SearchBuilderDialectMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param0", 0, nil, nil),
	}
}
func (h *SearchBuilderDialectMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param0", 0, nil),
	}
}
func (h *SearchBuilderDialectMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
