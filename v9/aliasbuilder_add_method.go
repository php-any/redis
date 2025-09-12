package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type AliasBuilderAddMethod struct {
	source *v9src.AliasBuilder
}

func (h *AliasBuilderAddMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param0, err := utils.ConvertFromIndex[string](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.Add(param0)
	return data.NewClassValue(NewAliasBuilderClassFrom(ret0), ctx), nil
}

func (h *AliasBuilderAddMethod) GetName() string            { return "add" }
func (h *AliasBuilderAddMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *AliasBuilderAddMethod) GetIsStatic() bool          { return true }
func (h *AliasBuilderAddMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param0", 0, nil, nil),
	}
}
func (h *AliasBuilderAddMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param0", 0, nil),
	}
}
func (h *AliasBuilderAddMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
