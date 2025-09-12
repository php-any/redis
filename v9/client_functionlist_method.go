package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type ClientFunctionListMethod struct {
	source *v9src.Client
}

func (h *ClientFunctionListMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[v9src.FunctionListQuery](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.FunctionList(ctx.GoContext(), param1)
	return data.NewClassValue(NewFunctionListCmdClassFrom(ret0), ctx), nil
}

func (h *ClientFunctionListMethod) GetName() string            { return "functionList" }
func (h *ClientFunctionListMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ClientFunctionListMethod) GetIsStatic() bool          { return true }
func (h *ClientFunctionListMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
	}
}
func (h *ClientFunctionListMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
	}
}
func (h *ClientFunctionListMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
