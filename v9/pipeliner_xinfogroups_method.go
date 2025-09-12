package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type PipelinerXInfoGroupsMethod struct {
	source v9src.Pipeliner
}

func (h *PipelinerXInfoGroupsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[string](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.XInfoGroups(ctx.GoContext(), param1)
	return data.NewClassValue(NewXInfoGroupsCmdClassFrom(ret0), ctx), nil
}

func (h *PipelinerXInfoGroupsMethod) GetName() string            { return "xInfoGroups" }
func (h *PipelinerXInfoGroupsMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *PipelinerXInfoGroupsMethod) GetIsStatic() bool          { return true }
func (h *PipelinerXInfoGroupsMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
	}
}
func (h *PipelinerXInfoGroupsMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
	}
}
func (h *PipelinerXInfoGroupsMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
