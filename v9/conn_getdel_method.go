package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type ConnGetDelMethod struct {
	source *v9src.Conn
}

func (h *ConnGetDelMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[string](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.GetDel(ctx.GoContext(), param1)
	return data.NewClassValue(NewStringCmdClassFrom(ret0), ctx), nil
}

func (h *ConnGetDelMethod) GetName() string            { return "getDel" }
func (h *ConnGetDelMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ConnGetDelMethod) GetIsStatic() bool          { return true }
func (h *ConnGetDelMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
	}
}
func (h *ConnGetDelMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
	}
}
func (h *ConnGetDelMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
