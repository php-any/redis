package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type ConnSlowLogGetMethod struct {
	source *v9src.Conn
}

func (h *ConnSlowLogGetMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[int64](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.SlowLogGet(ctx.GoContext(), param1)
	return data.NewClassValue(NewSlowLogCmdClassFrom(ret0), ctx), nil
}

func (h *ConnSlowLogGetMethod) GetName() string            { return "slowLogGet" }
func (h *ConnSlowLogGetMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ConnSlowLogGetMethod) GetIsStatic() bool          { return true }
func (h *ConnSlowLogGetMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
	}
}
func (h *ConnSlowLogGetMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
	}
}
func (h *ConnSlowLogGetMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
