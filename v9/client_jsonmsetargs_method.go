package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type ClientJSONMSetArgsMethod struct {
	source *v9src.Client
}

func (h *ClientJSONMSetArgsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[[]v9src.JSONSetArgs](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.JSONMSetArgs(ctx.GoContext(), param1)
	return data.NewClassValue(NewStatusCmdClassFrom(ret0), ctx), nil
}

func (h *ClientJSONMSetArgsMethod) GetName() string            { return "jSONMSetArgs" }
func (h *ClientJSONMSetArgsMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ClientJSONMSetArgsMethod) GetIsStatic() bool          { return true }
func (h *ClientJSONMSetArgsMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
	}
}
func (h *ClientJSONMSetArgsMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
	}
}
func (h *ClientJSONMSetArgsMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
