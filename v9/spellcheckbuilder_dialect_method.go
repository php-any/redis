package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type SpellCheckBuilderDialectMethod struct {
	source *v9src.SpellCheckBuilder
}

func (h *SpellCheckBuilderDialectMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param0, err := utils.ConvertFromIndex[int](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.Dialect(param0)
	return data.NewClassValue(NewSpellCheckBuilderClassFrom(ret0), ctx), nil
}

func (h *SpellCheckBuilderDialectMethod) GetName() string            { return "dialect" }
func (h *SpellCheckBuilderDialectMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *SpellCheckBuilderDialectMethod) GetIsStatic() bool          { return true }
func (h *SpellCheckBuilderDialectMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param0", 0, nil, nil),
	}
}
func (h *SpellCheckBuilderDialectMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param0", 0, nil),
	}
}
func (h *SpellCheckBuilderDialectMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
