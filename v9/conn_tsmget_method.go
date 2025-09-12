package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type ConnTSMGetMethod struct {
	source *v9src.Conn
}

func (h *ConnTSMGetMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[[]string](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.TSMGet(ctx.GoContext(), param1)
	return data.NewClassValue(NewMapStringSliceInterfaceCmdClassFrom(ret0), ctx), nil
}

func (h *ConnTSMGetMethod) GetName() string            { return "tSMGet" }
func (h *ConnTSMGetMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ConnTSMGetMethod) GetIsStatic() bool          { return true }
func (h *ConnTSMGetMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
	}
}
func (h *ConnTSMGetMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
	}
}
func (h *ConnTSMGetMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
