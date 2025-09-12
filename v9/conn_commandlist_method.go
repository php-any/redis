package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type ConnCommandListMethod struct {
	source *v9src.Conn
}

func (h *ConnCommandListMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[*v9src.FilterBy](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.CommandList(ctx.GoContext(), param1)
	return data.NewClassValue(NewStringSliceCmdClassFrom(ret0), ctx), nil
}

func (h *ConnCommandListMethod) GetName() string            { return "commandList" }
func (h *ConnCommandListMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ConnCommandListMethod) GetIsStatic() bool          { return true }
func (h *ConnCommandListMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
	}
}
func (h *ConnCommandListMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
	}
}
func (h *ConnCommandListMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
