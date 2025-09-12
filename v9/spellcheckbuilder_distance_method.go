package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type SpellCheckBuilderDistanceMethod struct {
	source *v9src.SpellCheckBuilder
}

func (h *SpellCheckBuilderDistanceMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param0, err := utils.ConvertFromIndex[int](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.Distance(param0)
	return data.NewClassValue(NewSpellCheckBuilderClassFrom(ret0), ctx), nil
}

func (h *SpellCheckBuilderDistanceMethod) GetName() string            { return "distance" }
func (h *SpellCheckBuilderDistanceMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *SpellCheckBuilderDistanceMethod) GetIsStatic() bool          { return true }
func (h *SpellCheckBuilderDistanceMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param0", 0, nil, nil),
	}
}
func (h *SpellCheckBuilderDistanceMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param0", 0, nil),
	}
}
func (h *SpellCheckBuilderDistanceMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
