package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
	"time"
)

type ConnClientPauseMethod struct {
	source *v9src.Conn
}

func (h *ConnClientPauseMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1Temp, err := utils.ConvertFromIndex[int64](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}
	param1 := time.Duration(param1Temp)

	ret0 := h.source.ClientPause(ctx.GoContext(), param1)
	return data.NewClassValue(NewBoolCmdClassFrom(ret0), ctx), nil
}

func (h *ConnClientPauseMethod) GetName() string            { return "clientPause" }
func (h *ConnClientPauseMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ConnClientPauseMethod) GetIsStatic() bool          { return true }
func (h *ConnClientPauseMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
	}
}
func (h *ConnClientPauseMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
	}
}
func (h *ConnClientPauseMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
