package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type ConnMonitorMethod struct {
	source *v9src.Conn
}

func (h *ConnMonitorMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[chan string](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.Monitor(ctx.GoContext(), param1)
	return data.NewClassValue(NewMonitorCmdClassFrom(ret0), ctx), nil
}

func (h *ConnMonitorMethod) GetName() string            { return "monitor" }
func (h *ConnMonitorMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ConnMonitorMethod) GetIsStatic() bool          { return true }
func (h *ConnMonitorMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
	}
}
func (h *ConnMonitorMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
	}
}
func (h *ConnMonitorMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
