package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type CursorBuilderCountMethod struct {
	source *v9src.CursorBuilder
}

func (h *CursorBuilderCountMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param0, err := utils.ConvertFromIndex[int](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.Count(param0)
	return data.NewClassValue(NewCursorBuilderClassFrom(ret0), ctx), nil
}

func (h *CursorBuilderCountMethod) GetName() string            { return "count" }
func (h *CursorBuilderCountMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *CursorBuilderCountMethod) GetIsStatic() bool          { return true }
func (h *CursorBuilderCountMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param0", 0, nil, nil),
	}
}
func (h *CursorBuilderCountMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param0", 0, nil),
	}
}
func (h *CursorBuilderCountMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
