package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type CursorBuilderActionMethod struct {
	source *v9src.CursorBuilder
}

func (h *CursorBuilderActionMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param0, err := utils.ConvertFromIndex[string](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.Action(param0)
	return data.NewClassValue(NewCursorBuilderClassFrom(ret0), ctx), nil
}

func (h *CursorBuilderActionMethod) GetName() string            { return "action" }
func (h *CursorBuilderActionMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *CursorBuilderActionMethod) GetIsStatic() bool          { return true }
func (h *CursorBuilderActionMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param0", 0, nil, nil),
	}
}
func (h *CursorBuilderActionMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param0", 0, nil),
	}
}
func (h *CursorBuilderActionMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
