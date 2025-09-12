package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type ConnXInfoStreamMethod struct {
	source *v9src.Conn
}

func (h *ConnXInfoStreamMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[string](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.XInfoStream(ctx.GoContext(), param1)
	return data.NewClassValue(NewXInfoStreamCmdClassFrom(ret0), ctx), nil
}

func (h *ConnXInfoStreamMethod) GetName() string            { return "xInfoStream" }
func (h *ConnXInfoStreamMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ConnXInfoStreamMethod) GetIsStatic() bool          { return true }
func (h *ConnXInfoStreamMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
	}
}
func (h *ConnXInfoStreamMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
	}
}
func (h *ConnXInfoStreamMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
