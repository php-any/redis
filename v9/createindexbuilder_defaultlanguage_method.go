package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type CreateIndexBuilderDefaultLanguageMethod struct {
	source *v9src.CreateIndexBuilder
}

func (h *CreateIndexBuilderDefaultLanguageMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param0, err := utils.ConvertFromIndex[string](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.DefaultLanguage(param0)
	return data.NewClassValue(NewCreateIndexBuilderClassFrom(ret0), ctx), nil
}

func (h *CreateIndexBuilderDefaultLanguageMethod) GetName() string { return "defaultLanguage" }
func (h *CreateIndexBuilderDefaultLanguageMethod) GetModifier() data.Modifier {
	return data.ModifierPublic
}
func (h *CreateIndexBuilderDefaultLanguageMethod) GetIsStatic() bool { return true }
func (h *CreateIndexBuilderDefaultLanguageMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param0", 0, nil, nil),
	}
}
func (h *CreateIndexBuilderDefaultLanguageMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param0", 0, nil),
	}
}
func (h *CreateIndexBuilderDefaultLanguageMethod) GetReturnType() data.Types {
	return data.NewBaseType("void")
}
