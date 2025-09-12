package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type SearchBuilderLanguageMethod struct {
	source *v9src.SearchBuilder
}

func (h *SearchBuilderLanguageMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param0, err := utils.ConvertFromIndex[string](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.Language(param0)
	return data.NewClassValue(NewSearchBuilderClassFrom(ret0), ctx), nil
}

func (h *SearchBuilderLanguageMethod) GetName() string            { return "language" }
func (h *SearchBuilderLanguageMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *SearchBuilderLanguageMethod) GetIsStatic() bool          { return true }
func (h *SearchBuilderLanguageMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param0", 0, nil, nil),
	}
}
func (h *SearchBuilderLanguageMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param0", 0, nil),
	}
}
func (h *SearchBuilderLanguageMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
