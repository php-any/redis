package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type SearchBuilderSlopMethod struct {
	source *v9src.SearchBuilder
}

func (h *SearchBuilderSlopMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param0, err := utils.ConvertFromIndex[int](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.Slop(param0)
	return data.NewClassValue(NewSearchBuilderClassFrom(ret0), ctx), nil
}

func (h *SearchBuilderSlopMethod) GetName() string            { return "slop" }
func (h *SearchBuilderSlopMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *SearchBuilderSlopMethod) GetIsStatic() bool          { return true }
func (h *SearchBuilderSlopMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param0", 0, nil, nil),
	}
}
func (h *SearchBuilderSlopMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param0", 0, nil),
	}
}
func (h *SearchBuilderSlopMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
