package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type ClientClientKillMethod struct {
	source *v9src.Client
}

func (h *ClientClientKillMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[string](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.ClientKill(ctx.GoContext(), param1)
	return data.NewClassValue(NewStatusCmdClassFrom(ret0), ctx), nil
}

func (h *ClientClientKillMethod) GetName() string            { return "clientKill" }
func (h *ClientClientKillMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ClientClientKillMethod) GetIsStatic() bool          { return true }
func (h *ClientClientKillMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
	}
}
func (h *ClientClientKillMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
	}
}
func (h *ClientClientKillMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
