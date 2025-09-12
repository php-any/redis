package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type PipelinerJSONMSetArgsMethod struct {
	source v9src.Pipeliner
}

func (h *PipelinerJSONMSetArgsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[[]v9src.JSONSetArgs](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.JSONMSetArgs(ctx.GoContext(), param1)
	return data.NewClassValue(NewStatusCmdClassFrom(ret0), ctx), nil
}

func (h *PipelinerJSONMSetArgsMethod) GetName() string            { return "jSONMSetArgs" }
func (h *PipelinerJSONMSetArgsMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *PipelinerJSONMSetArgsMethod) GetIsStatic() bool          { return true }
func (h *PipelinerJSONMSetArgsMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
	}
}
func (h *PipelinerJSONMSetArgsMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
	}
}
func (h *PipelinerJSONMSetArgsMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
