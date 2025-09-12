package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type SearchBuilderTimeoutMethod struct {
	source *v9src.SearchBuilder
}

func (h *SearchBuilderTimeoutMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param0, err := utils.ConvertFromIndex[int](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.Timeout(param0)
	return data.NewClassValue(NewSearchBuilderClassFrom(ret0), ctx), nil
}

func (h *SearchBuilderTimeoutMethod) GetName() string            { return "timeout" }
func (h *SearchBuilderTimeoutMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *SearchBuilderTimeoutMethod) GetIsStatic() bool          { return true }
func (h *SearchBuilderTimeoutMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param0", 0, nil, nil),
	}
}
func (h *SearchBuilderTimeoutMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param0", 0, nil),
	}
}
func (h *SearchBuilderTimeoutMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
