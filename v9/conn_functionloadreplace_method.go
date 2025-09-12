package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type ConnFunctionLoadReplaceMethod struct {
	source *v9src.Conn
}

func (h *ConnFunctionLoadReplaceMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[string](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.FunctionLoadReplace(ctx.GoContext(), param1)
	return data.NewClassValue(NewStringCmdClassFrom(ret0), ctx), nil
}

func (h *ConnFunctionLoadReplaceMethod) GetName() string            { return "functionLoadReplace" }
func (h *ConnFunctionLoadReplaceMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ConnFunctionLoadReplaceMethod) GetIsStatic() bool          { return true }
func (h *ConnFunctionLoadReplaceMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
	}
}
func (h *ConnFunctionLoadReplaceMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
	}
}
func (h *ConnFunctionLoadReplaceMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
