package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type ClientCFReserveWithArgsMethod struct {
	source *v9src.Client
}

func (h *ClientCFReserveWithArgsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[string](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}
	param2, err := utils.ConvertFromIndex[*v9src.CFReserveOptions](ctx, 1)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.CFReserveWithArgs(ctx.GoContext(), param1, param2)
	return data.NewClassValue(NewStatusCmdClassFrom(ret0), ctx), nil
}

func (h *ClientCFReserveWithArgsMethod) GetName() string            { return "cFReserveWithArgs" }
func (h *ClientCFReserveWithArgsMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ClientCFReserveWithArgsMethod) GetIsStatic() bool          { return true }
func (h *ClientCFReserveWithArgsMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
		node.NewParameter(nil, "param2", 1, nil, nil),
	}
}
func (h *ClientCFReserveWithArgsMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
		node.NewVariable(nil, "param2", 1, nil),
	}
}
func (h *ClientCFReserveWithArgsMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
