package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type ClientDebugObjectMethod struct {
	source *v9src.Client
}

func (h *ClientDebugObjectMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[string](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.DebugObject(ctx.GoContext(), param1)
	return data.NewClassValue(NewStringCmdClassFrom(ret0), ctx), nil
}

func (h *ClientDebugObjectMethod) GetName() string            { return "debugObject" }
func (h *ClientDebugObjectMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ClientDebugObjectMethod) GetIsStatic() bool          { return true }
func (h *ClientDebugObjectMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
	}
}
func (h *ClientDebugObjectMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
	}
}
func (h *ClientDebugObjectMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
