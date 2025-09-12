package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type AliasBuilderUpdateMethod struct {
	source *v9src.AliasBuilder
}

func (h *AliasBuilderUpdateMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param0, err := utils.ConvertFromIndex[string](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.Update(param0)
	return data.NewClassValue(NewAliasBuilderClassFrom(ret0), ctx), nil
}

func (h *AliasBuilderUpdateMethod) GetName() string            { return "update" }
func (h *AliasBuilderUpdateMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *AliasBuilderUpdateMethod) GetIsStatic() bool          { return true }
func (h *AliasBuilderUpdateMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param0", 0, nil, nil),
	}
}
func (h *AliasBuilderUpdateMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param0", 0, nil),
	}
}
func (h *AliasBuilderUpdateMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
