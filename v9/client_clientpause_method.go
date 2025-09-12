package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
	"time"
)

type ClientClientPauseMethod struct {
	source *v9src.Client
}

func (h *ClientClientPauseMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1Temp, err := utils.ConvertFromIndex[int64](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}
	param1 := time.Duration(param1Temp)

	ret0 := h.source.ClientPause(ctx.GoContext(), param1)
	return data.NewClassValue(NewBoolCmdClassFrom(ret0), ctx), nil
}

func (h *ClientClientPauseMethod) GetName() string            { return "clientPause" }
func (h *ClientClientPauseMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ClientClientPauseMethod) GetIsStatic() bool          { return true }
func (h *ClientClientPauseMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
	}
}
func (h *ClientClientPauseMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
	}
}
func (h *ClientClientPauseMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
