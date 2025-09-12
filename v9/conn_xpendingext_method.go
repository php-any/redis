package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type ConnXPendingExtMethod struct {
	source *v9src.Conn
}

func (h *ConnXPendingExtMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[*v9src.XPendingExtArgs](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.XPendingExt(ctx.GoContext(), param1)
	return data.NewClassValue(NewXPendingExtCmdClassFrom(ret0), ctx), nil
}

func (h *ConnXPendingExtMethod) GetName() string            { return "xPendingExt" }
func (h *ConnXPendingExtMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ConnXPendingExtMethod) GetIsStatic() bool          { return true }
func (h *ConnXPendingExtMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
	}
}
func (h *ConnXPendingExtMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
	}
}
func (h *ConnXPendingExtMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
