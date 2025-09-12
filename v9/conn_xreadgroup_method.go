package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type ConnXReadGroupMethod struct {
	source *v9src.Conn
}

func (h *ConnXReadGroupMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[*v9src.XReadGroupArgs](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.XReadGroup(ctx.GoContext(), param1)
	return data.NewClassValue(NewXStreamSliceCmdClassFrom(ret0), ctx), nil
}

func (h *ConnXReadGroupMethod) GetName() string            { return "xReadGroup" }
func (h *ConnXReadGroupMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ConnXReadGroupMethod) GetIsStatic() bool          { return true }
func (h *ConnXReadGroupMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
	}
}
func (h *ConnXReadGroupMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
	}
}
func (h *ConnXReadGroupMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
