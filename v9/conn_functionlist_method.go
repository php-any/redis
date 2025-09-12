package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type ConnFunctionListMethod struct {
	source *v9src.Conn
}

func (h *ConnFunctionListMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[v9src.FunctionListQuery](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.FunctionList(ctx.GoContext(), param1)
	return data.NewClassValue(NewFunctionListCmdClassFrom(ret0), ctx), nil
}

func (h *ConnFunctionListMethod) GetName() string            { return "functionList" }
func (h *ConnFunctionListMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ConnFunctionListMethod) GetIsStatic() bool          { return true }
func (h *ConnFunctionListMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
	}
}
func (h *ConnFunctionListMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
	}
}
func (h *ConnFunctionListMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
