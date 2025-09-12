package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type ClientLCSMethod struct {
	source *v9src.Client
}

func (h *ClientLCSMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[*v9src.LCSQuery](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.LCS(ctx.GoContext(), param1)
	return data.NewClassValue(NewLCSCmdClassFrom(ret0), ctx), nil
}

func (h *ClientLCSMethod) GetName() string            { return "lCS" }
func (h *ClientLCSMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ClientLCSMethod) GetIsStatic() bool          { return true }
func (h *ClientLCSMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
	}
}
func (h *ClientLCSMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
	}
}
func (h *ClientLCSMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
