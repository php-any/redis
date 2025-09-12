package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type ConnTSCreateMethod struct {
	source *v9src.Conn
}

func (h *ConnTSCreateMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[string](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.TSCreate(ctx.GoContext(), param1)
	return data.NewClassValue(NewStatusCmdClassFrom(ret0), ctx), nil
}

func (h *ConnTSCreateMethod) GetName() string            { return "tSCreate" }
func (h *ConnTSCreateMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ConnTSCreateMethod) GetIsStatic() bool          { return true }
func (h *ConnTSCreateMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
	}
}
func (h *ConnTSCreateMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
	}
}
func (h *ConnTSCreateMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
