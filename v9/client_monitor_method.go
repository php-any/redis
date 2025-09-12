package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type ClientMonitorMethod struct {
	source *v9src.Client
}

func (h *ClientMonitorMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[chan string](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.Monitor(ctx.GoContext(), param1)
	return data.NewClassValue(NewMonitorCmdClassFrom(ret0), ctx), nil
}

func (h *ClientMonitorMethod) GetName() string            { return "monitor" }
func (h *ClientMonitorMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ClientMonitorMethod) GetIsStatic() bool          { return true }
func (h *ClientMonitorMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
	}
}
func (h *ClientMonitorMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
	}
}
func (h *ClientMonitorMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
