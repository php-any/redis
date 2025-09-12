package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type PipelinerFunctionListMethod struct {
	source v9src.Pipeliner
}

func (h *PipelinerFunctionListMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[v9src.FunctionListQuery](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.FunctionList(ctx.GoContext(), param1)
	return data.NewClassValue(NewFunctionListCmdClassFrom(ret0), ctx), nil
}

func (h *PipelinerFunctionListMethod) GetName() string            { return "functionList" }
func (h *PipelinerFunctionListMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *PipelinerFunctionListMethod) GetIsStatic() bool          { return true }
func (h *PipelinerFunctionListMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
	}
}
func (h *PipelinerFunctionListMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
	}
}
func (h *PipelinerFunctionListMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
